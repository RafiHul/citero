package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"citero-api/internal/aiclient"
	"citero-api/internal/auth"
	"citero-api/internal/httpx"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func validateAskRequest(in AskRequest) (string, *uuid.UUID, error) {
	fields := make(map[string]string)

	question := strings.TrimSpace(in.Question)
	if question == "" {
		fields["question"] = "Pertanyaan tidak boleh kosong"
	} else if len([]rune(question)) > 2000 {
		fields["question"] = "Pertanyaan maksimal 2000 karakter"
	}

	var sessionID *uuid.UUID
	if in.SessionID != nil {
		raw := strings.TrimSpace(*in.SessionID)
		if raw != "" {
			parsed, err := uuid.Parse(raw)
			if err != nil || parsed == uuid.Nil {
				fields["session_id"] = "session_id harus berupa UUID valid"
			} else {
				sessionID = &parsed
			}
		}
	}

	if len(fields) > 0 {
		return "", nil, httpx.NewValidationFault(fields)
	}
	return question, sessionID, nil
}

func (s *Service) resolveOrCreateSession(
	ctx context.Context,
	actor *auth.Actor,
	sessionID *uuid.UUID,
	question string,
) (ChatSession, error) {
	if sessionID != nil {
		var existing ChatSession
		err := s.db.WithContext(ctx).
			Where("id = ? AND organization_id = ? AND user_id = ?", *sessionID, actor.OrgID, actor.UserID).
			First(&existing).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ChatSession{}, ErrSessionNotFound
			}
			return ChatSession{}, err
		}
		return existing, nil
	}

	title := buildSessionTitle(question)
	now := time.Now()
	created := ChatSession{
		ID:             uuid.New(),
		OrganizationID: actor.OrgID,
		UserID:         actor.UserID,
		Title:          &title,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.db.WithContext(ctx).Create(&created).Error; err != nil {
		return ChatSession{}, err
	}
	return created, nil
}

func (s *Service) persistChatTurnAndAudit(
	ctx context.Context,
	actor *auth.Actor,
	sessionID uuid.UUID,
	question string,
	answer string,
	citations []CitationDTO,
	isGrounded bool,
	latencyMs int,
) (MessageDTO, error) {
	emptyJSON, err := marshalCitations([]CitationDTO{})
	if err != nil {
		return MessageDTO{}, err
	}
	assistantCitationsJSON, err := marshalCitations(citations)
	if err != nil {
		return MessageDTO{}, err
	}

	userNow := time.Now()
	assistantNow := userNow.Add(time.Millisecond)

	userMsg := ChatMessage{
		ID:           uuid.New(),
		SessionID:    sessionID,
		Sender:       SenderUser,
		Content:      question,
		CitationsRaw: emptyJSON,
		IsGrounded:   true,
		CreatedAt:    userNow,
	}

	assistantMsg := ChatMessage{
		ID:           uuid.New(),
		SessionID:    sessionID,
		Sender:       SenderAssistant,
		Content:      answer,
		CitationsRaw: assistantCitationsJSON,
		IsGrounded:   isGrounded,
		CreatedAt:    assistantNow,
	}

	auditLog := QueryAuditLog{
		ID:               uuid.New(),
		OrganizationID:   actor.OrgID,
		UserID:           actor.UserID,
		Question:         question,
		CitedDocumentIDs: extractUniqueDocIDs(citations),
		IsGrounded:       isGrounded,
		LatencyMs:        latencyMs,
		CreatedAt:        assistantNow,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&userMsg).Error; err != nil {
			return err
		}
		if err := tx.Create(&assistantMsg).Error; err != nil {
			return err
		}
		if err := tx.Model(&ChatSession{}).
			Where("id = ? AND organization_id = ?", sessionID, actor.OrgID).
			Update("updated_at", assistantNow).Error; err != nil {
			return err
		}
		return tx.Create(&auditLog).Error
	})
	if err != nil {
		return MessageDTO{}, err
	}

	if citations == nil {
		citations = []CitationDTO{}
	}

	return MessageDTO{
		ID:         assistantMsg.ID,
		Sender:     assistantMsg.Sender,
		IsGrounded: assistantMsg.IsGrounded,
		Content:    assistantMsg.Content,
		Citations:  citations,
		CreatedAt:  assistantMsg.CreatedAt,
	}, nil
}

// verifyAndEnrichAnswer menerapkan 3 lapis validasi post-LLM sesuai ai_rag_spec.md:
// 1. Hanya menerima chunk_id yang benar-benar ada di daftar pre-filtered chunks yang dikirim ke Mastra.
// 2. Jika is_grounded == true tetapi sitasi valid kosong, otomatis menurunkan ke SafeFallbackMessage.
// 3. Melengkapi metadata dokumen, versi, halaman/bagian, dan label sitasi langsung dari record PostgreSQL.
func verifyAndEnrichAnswer(aiOut *aiclient.AskOutput, retrieved []RetrievedChunk) (string, []CitationDTO, bool) {
	if aiOut == nil {
		return SafeFallbackMessage, []CitationDTO{}, false
	}

	if !aiOut.IsGrounded {
		ans := strings.TrimSpace(aiOut.Answer)
		if ans == "" {
			ans = SafeFallbackMessage
		}
		return ans, []CitationDTO{}, false
	}

	allowed := make(map[uuid.UUID]RetrievedChunk, len(retrieved))
	for _, ch := range retrieved {
		allowed[ch.ChunkID] = ch
	}

	seen := make(map[uuid.UUID]struct{})
	validCitations := make([]CitationDTO, 0, len(aiOut.Citations))

	for _, c := range aiOut.Citations {
		parsedID, err := uuid.Parse(strings.TrimSpace(c.ChunkID))
		if err != nil || parsedID == uuid.Nil {
			continue
		}
		src, ok := allowed[parsedID]
		if !ok {
			continue
		}
		if _, dup := seen[parsedID]; dup {
			continue
		}
		seen[parsedID] = struct{}{}

		quote := resolveVerifiedQuote(c.Quote, src.Content)

		validCitations = append(validCitations, CitationDTO{
			ChunkID:       src.ChunkID,
			DocumentID:    src.DocumentID,
			DocumentTitle: src.DocumentTitle,
			Version:       src.Version,
			PageNumber:    src.PageNumber,
			SectionTitle:  src.SectionTitle,
			Label:         formatCitationLabel(src.DocumentTitle, src.Version, src.PageNumber, src.SectionTitle),
			Quote:         quote,
		})
	}

	ans := strings.TrimSpace(aiOut.Answer)
	if len(validCitations) == 0 || ans == "" {
		return SafeFallbackMessage, []CitationDTO{}, false
	}

	return ans, validCitations, true
}

func toContextChunks(retrieved []RetrievedChunk) []aiclient.ContextChunk {
	out := make([]aiclient.ContextChunk, 0, len(retrieved))
	for _, ch := range retrieved {
		out = append(out, aiclient.ContextChunk{
			ChunkID:       ch.ChunkID.String(),
			DocumentTitle: ch.DocumentTitle,
			Version:       ch.Version,
			Location:      formatLocationLabel(ch.PageNumber, ch.SectionTitle),
			Content:       ch.Content,
		})
	}
	return out
}

func formatLocationLabel(pageNumber *int, sectionTitle *string) string {
	if pageNumber != nil && *pageNumber > 0 {
		return fmt.Sprintf("Hal. %d", *pageNumber)
	}
	if sectionTitle != nil && strings.TrimSpace(*sectionTitle) != "" {
		return strings.TrimSpace(*sectionTitle)
	}
	return "Dokumen"
}

func formatCitationLabel(docTitle, version string, pageNumber *int, sectionTitle *string) string {
	base := strings.TrimSpace(docTitle)
	if strings.TrimSpace(version) != "" {
		base = fmt.Sprintf("%s %s", base, strings.TrimSpace(version))
	}
	if pageNumber != nil && *pageNumber > 0 {
		return fmt.Sprintf("%s • Hal. %d", base, *pageNumber)
	}
	if sectionTitle != nil && strings.TrimSpace(*sectionTitle) != "" {
		return fmt.Sprintf("%s • %s", base, strings.TrimSpace(*sectionTitle))
	}
	return base
}

func extractUniqueDocIDs(citations []CitationDTO) UUIDArray {
	seen := make(map[uuid.UUID]struct{}, len(citations))
	out := make(UUIDArray, 0, len(citations))
	for _, c := range citations {
		if _, exists := seen[c.DocumentID]; !exists {
			seen[c.DocumentID] = struct{}{}
			out = append(out, c.DocumentID)
		}
	}
	return out
}

func toMessageDTO(m ChatMessage) (MessageDTO, error) {
	citations := []CitationDTO{}
	if len(m.CitationsRaw) > 0 {
		if err := json.Unmarshal(m.CitationsRaw, &citations); err != nil {
			return MessageDTO{}, err
		}
	}
	if citations == nil {
		citations = []CitationDTO{}
	}
	return MessageDTO{
		ID:         m.ID,
		Sender:     m.Sender,
		IsGrounded: m.IsGrounded,
		Content:    m.Content,
		Citations:  citations,
		CreatedAt:  m.CreatedAt,
	}, nil
}

func buildSessionTitle(question string) string {
	return truncateRunes(strings.TrimSpace(question), 100)
}

func derefTitle(t *string) string {
	if t == nil || strings.TrimSpace(*t) == "" {
		return "Percakapan Baru"
	}
	return *t
}

func truncateRunes(s string, max int) string {
	runes := []rune(strings.TrimSpace(s))
	if len(runes) <= max {
		return string(runes)
	}
	return strings.TrimSpace(string(runes[:max])) + "..."
}

// resolveVerifiedQuote memastikan kutipan yang dikembalikan LLM benar-benar berasal dari teks asli chunk
// (setelah normalisasi whitespace & tanda kutip). Jika LLM mengarang kutipan, diganti otomatis dengan cuplikan asli chunk.
func resolveVerifiedQuote(llmQuote string, chunkContent string) string {
	normContent := normalizeSpaces(chunkContent)
	if normContent == "" {
		return ""
	}

	cleaned := strings.TrimSpace(llmQuote)
	cleaned = strings.Trim(cleaned, "\"'`“”‘’")
	cleaned = strings.TrimPrefix(cleaned, "...")
	cleaned = strings.TrimSuffix(cleaned, "...")
	cleaned = strings.TrimPrefix(cleaned, "…")
	cleaned = strings.TrimSuffix(cleaned, "…")
	normQuote := normalizeSpaces(cleaned)

	if len([]rune(normQuote)) >= 8 {
		if strings.Contains(normContent, normQuote) {
			return truncateRunes(normQuote, 280)
		}
		if exactSlice, ok := findCaseInsensitiveSubstring(normContent, normQuote); ok {
			return truncateRunes(exactSlice, 280)
		}
	}

	return truncateRunes(normContent, 160)
}

func normalizeSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func findCaseInsensitiveSubstring(haystack, needle string) (string, bool) {
	hRunes := []rune(haystack)
	nRunes := []rune(needle)
	if len(nRunes) == 0 || len(nRunes) > len(hRunes) {
		return "", false
	}

	limit := len(hRunes) - len(nRunes)
	for i := 0; i <= limit; i++ {
		if strings.EqualFold(string(hRunes[i:i+len(nRunes)]), needle) {
			return string(hRunes[i : i+len(nRunes)]), true
		}
	}
	return "", false
}
