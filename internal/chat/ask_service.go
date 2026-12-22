package chat

import (
	"context"
	"time"

	"citero-api/internal/aiclient"
	"citero-api/internal/auth"
)

func (s *Service) Ask(ctx context.Context, actor *auth.Actor, in AskRequest) (*AskResponse, error) {
	question, requestedSessionID, err := validateAskRequest(in)
	if err != nil {
		return nil, err
	}

	start := time.Now()

	// 1. Pastikan organisasi sudah mengatur model LLM sebelum membuat sesi atau memanggil embedding
	llmCfg, err := s.llmSettings.GetDecryptedLLMConfig(ctx, actor.OrgID)
	if err != nil {
		return nil, err
	}

	// 2. Validasi kepemilikan session_id (jika dikirim) atau buat sesi baru
	session, err := s.resolveOrCreateSession(ctx, actor, requestedSessionID, question)
	if err != nil {
		return nil, err
	}

	// 3. Embed pertanyaan pengguna
	queryVec, err := s.ai.Embed(ctx, question)
	if err != nil {
		return nil, err
	}

	// 4. Pre-filtered pgvector retrieval (terkunci pada organization_id + RBAC + status published)
	retrieved, err := s.chunks.SearchAuthorizedChunks(ctx, actor, queryVec, s.similarityThreshold, DefaultTopK)
	if err != nil {
		return nil, err
	}

	// 5. Short-Circuit Anti-Halusinasi: jika 0 chunk lolos threshold, jangan panggil LLM
	finalAnswer := SafeFallbackMessage
	finalCitations := []CitationDTO{}
	isGrounded := false

	if len(retrieved) > 0 {
		aiOut, askErr := s.ai.Ask(ctx, aiclient.AskInput{
			LLMConfig: aiclient.LLMConfig{
				BaseURL:     llmCfg.BaseURL,
				APIKey:      llmCfg.APIKey,
				ModelName:   llmCfg.ModelName,
				Temperature: llmCfg.Temperature,
				MaxTokens:   llmCfg.MaxTokens,
			},
			Question: question,
			Chunks:   toContextChunks(retrieved),
		})
		if askErr != nil {
			return nil, askErr
		}

		// 6. Defense-in-Depth Post-LLM Verification & Metadata Enrichment dari DB
		finalAnswer, finalCitations, isGrounded = verifyAndEnrichAnswer(aiOut, retrieved)
	}

	// 7. Simpan pesan user, pesan assistant, update timestamp sesi, dan catat query_audit_logs
	latencyMs := int(time.Since(start).Milliseconds())
	assistantMsg, err := s.persistChatTurnAndAudit(
		ctx,
		actor,
		session.ID,
		question,
		finalAnswer,
		finalCitations,
		isGrounded,
		latencyMs,
	)
	if err != nil {
		return nil, err
	}

	return &AskResponse{
		SessionID: session.ID,
		Message:   assistantMsg,
	}, nil
}
