package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"citero-api/internal/aiclient"
	"citero-api/internal/auth"
	"citero-api/internal/httpx"
	"citero-api/internal/settings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestDefenseInDepthCitationVerification(t *testing.T) {
	chunkID1 := uuid.New()
	docID1 := uuid.New()
	page4 := 4

	retrieved := []RetrievedChunk{
		{
			ChunkID:       chunkID1,
			DocumentID:    docID1,
			DocumentTitle: "SOP Layanan Pasien",
			Version:       "v2.0",
			PageNumber:    &page4,
			Content:       "Pembatalan H-1 mendapatkan refund 50%.",
			Similarity:    0.82,
		},
	}

	// 1. Sitasi valid + sitasi halusinasi (fiktif) -> fiktif wajib dibuang, metadata diambil dari DB
	hallucinatedID := uuid.New()
	ans, citations, grounded := verifyAndEnrichAnswer(&aiclient.AskOutput{
		IsGrounded: true,
		Answer:     "Refund adalah 50% untuk pembatalan H-1.",
		Citations: []aiclient.AskCitation{
			{ChunkID: hallucinatedID.String(), Quote: "kutipan karangan LLM"},
			{ChunkID: chunkID1.String(), Quote: "Pembatalan H-1 mendapatkan refund 50%."},
			{ChunkID: chunkID1.String(), Quote: "duplikat chunk yang sama"},
		},
	}, retrieved)

	if !grounded {
		t.Fatal("expected answer to remain grounded when at least 1 valid citation exists")
	}
	if len(citations) != 1 {
		t.Fatalf("expected exactly 1 verified deduplicated citation, got %d", len(citations))
	}
	if citations[0].ChunkID != chunkID1 || citations[0].DocumentID != docID1 {
		t.Fatalf("unexpected citation IDs: %+v", citations[0])
	}
	if citations[0].Label != "SOP Layanan Pasien v2.0 • Hal. 4" {
		t.Fatalf("unexpected citation label: %q", citations[0].Label)
	}
	if ans != "Refund adalah 50% untuk pembatalan H-1." {
		t.Fatalf("unexpected answer: %q", ans)
	}

	// 2. Enforce Citation Gate: LLM mengklaim is_grounded=true tapi SEMUA chunk_id fiktif -> wajib turun ke SafeFallbackMessage!
	ans2, citations2, grounded2 := verifyAndEnrichAnswer(&aiclient.AskOutput{
		IsGrounded: true,
		Answer:     "Jawaban tanpa sitasi sah",
		Citations: []aiclient.AskCitation{
			{ChunkID: uuid.New().String(), Quote: "fiktif"},
		},
	}, retrieved)

	if grounded2 || len(citations2) != 0 || ans2 != SafeFallbackMessage {
		t.Fatalf("expected safe fallback when all citations are hallucinated, got grounded=%v citations=%d ans=%q", grounded2, len(citations2), ans2)
	}

	// 3. Verifikasi Quote Anti-Halusinasi: jika chunk_id valid TAPI teks quote dikarang LLM -> quote wajib diganti teks asli chunk!
	fabricatedQuote := "Pasien mendapatkan refund penuh 100% tanpa potongan apa pun."
	_, citations3, grounded3 := verifyAndEnrichAnswer(&aiclient.AskOutput{
		IsGrounded: true,
		Answer:     "Refund H-1 adalah 50%.",
		Citations: []aiclient.AskCitation{
			{ChunkID: chunkID1.String(), Quote: fabricatedQuote},
		},
	}, retrieved)

	if !grounded3 || len(citations3) != 1 {
		t.Fatalf("expected grounded=true with 1 citation, got grounded=%v len=%d", grounded3, len(citations3))
	}
	if citations3[0].Quote == fabricatedQuote {
		t.Fatal("SECURITY FAILURE: fabricated LLM quote was not replaced with authentic chunk text!")
	}
	if citations3[0].Quote != "Pembatalan H-1 mendapatkan refund 50%." {
		t.Fatalf("expected authentic chunk excerpt, got %q", citations3[0].Quote)
	}
}

type fakeActorLoader struct {
	actors map[uuid.UUID]*auth.Actor
}

func (f *fakeActorLoader) LoadActiveActor(_ context.Context, userID, orgID uuid.UUID) (*auth.Actor, error) {
	a, ok := f.actors[userID]
	if !ok || a.OrgID != orgID {
		return nil, auth.ErrNotFound
	}
	return a, nil
}

type fakeChatService struct {
	llmConfigured map[uuid.UUID]bool
	allowedChunks map[uuid.UUID]struct {
		orgID       uuid.UUID
		accessLevel string
		divisionID  *uuid.UUID
		detail      ChunkDetailDTO
	}
	askCalledCount int
}

func (f *fakeChatService) Ask(_ context.Context, actor *auth.Actor, in AskRequest) (*AskResponse, error) {
	question, _, err := validateAskRequest(in)
	if err != nil {
		return nil, err
	}
	if !f.llmConfigured[actor.OrgID] {
		return nil, settings.ErrLLMNotConfigured
	}

	// Simulasi pre-retrieval RBAC filter
	var authorized []RetrievedChunk
	for id, ch := range f.allowedChunks {
		if ch.orgID != actor.OrgID {
			continue
		}
		if actor.Role == auth.RoleStaff {
			if ch.accessLevel == "manager_only" {
				continue
			}
			if ch.accessLevel == "division_only" && !containsUUID(actor.DivisionIDs, ch.divisionID) {
				continue
			}
		}
		authorized = append(authorized, RetrievedChunk{
			ChunkID:       id,
			DocumentID:    ch.detail.DocumentID,
			DocumentTitle: ch.detail.DocumentTitle,
			Version:       ch.detail.Version,
			PageNumber:    ch.detail.PageNumber,
			Content:       ch.detail.Content,
		})
	}

	// Short-circuit jika 0 chunks lolos RBAC -> jangan panggil LLM!
	if len(authorized) == 0 || question == "Bagaimana cuaca hari ini?" {
		return &AskResponse{
			SessionID: uuid.New(),
			Message: MessageDTO{
				ID:         uuid.New(),
				Sender:     SenderAssistant,
				IsGrounded: false,
				Content:    SafeFallbackMessage,
				Citations:  []CitationDTO{},
				CreatedAt:  time.Now(),
			},
		}, nil
	}

	f.askCalledCount++
	ans, cits, grounded := verifyAndEnrichAnswer(&aiclient.AskOutput{
		IsGrounded: true,
		Answer:     "Berdasarkan SOP resmi: " + authorized[0].Content,
		Citations:  []aiclient.AskCitation{{ChunkID: authorized[0].ChunkID.String(), Quote: authorized[0].Content}},
	}, authorized)

	return &AskResponse{
		SessionID: uuid.New(),
		Message: MessageDTO{
			ID:         uuid.New(),
			Sender:     SenderAssistant,
			IsGrounded: grounded,
			Content:    ans,
			Citations:  cits,
			CreatedAt:  time.Now(),
		},
	}, nil
}

func (f *fakeChatService) ListSessions(_ context.Context, _ *auth.Actor, page, limit int) (*ListSessionsResponse, error) {
	return &ListSessionsResponse{
		Sessions: []SessionSummaryDTO{},
		Meta:     PaginationMeta{Page: page, Limit: limit, Total: 0},
	}, nil
}

func (f *fakeChatService) GetSessionMessages(_ context.Context, _ *auth.Actor, _ uuid.UUID) (*SessionMessagesResponse, error) {
	return nil, ErrSessionNotFound
}

func (f *fakeChatService) GetChunkDetail(_ context.Context, actor *auth.Actor, chunkID uuid.UUID) (*ChunkDetailDTO, error) {
	ch, ok := f.allowedChunks[chunkID]
	if !ok || ch.orgID != actor.OrgID {
		return nil, ErrChunkNotFound
	}
	if actor.Role == auth.RoleStaff {
		if ch.accessLevel == "manager_only" {
			return nil, ErrChunkNotFound
		}
		if ch.accessLevel == "division_only" && !containsUUID(actor.DivisionIDs, ch.divisionID) {
			return nil, ErrChunkNotFound
		}
	}
	return &ch.detail, nil
}

func containsUUID(list []uuid.UUID, target *uuid.UUID) bool {
	if target == nil {
		return false
	}
	for _, id := range list {
		if id == *target {
			return true
		}
	}
	return false
}

func TestChatHandlerZeroLeakageAndLLMNotConfigured(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtMgr, _ := auth.NewJWTManager("super-secret-jwt-key-minimal-16-chars", time.Hour)

	orgA := uuid.New()
	orgB := uuid.New()
	divCS := uuid.New()
	divHR := uuid.New()
	adminA := uuid.New()
	staffCS := uuid.New()
	staffOrgB := uuid.New()

	loader := &fakeActorLoader{
		actors: map[uuid.UUID]*auth.Actor{
			adminA:    {UserID: adminA, OrgID: orgA, Role: auth.RoleAdmin, IsActive: true},
			staffCS:   {UserID: staffCS, OrgID: orgA, Role: auth.RoleStaff, IsActive: true, DivisionIDs: []uuid.UUID{divCS}},
			staffOrgB: {UserID: staffOrgB, OrgID: orgB, Role: auth.RoleStaff, IsActive: true},
		},
	}

	managerChunkID := uuid.New()
	hrChunkID := uuid.New()
	page2 := 2

	svc := &fakeChatService{
		llmConfigured: map[uuid.UUID]bool{orgA: false, orgB: true},
		allowedChunks: map[uuid.UUID]struct {
			orgID       uuid.UUID
			accessLevel string
			divisionID  *uuid.UUID
			detail      ChunkDetailDTO
		}{
			managerChunkID: {
				orgID:       orgA,
				accessLevel: "manager_only",
				detail: ChunkDetailDTO{
					ID:            managerChunkID,
					DocumentID:    uuid.New(),
					DocumentTitle: "Skema Bonus Manajer",
					Version:       "v1.0",
					PageNumber:    &page2,
					Content:       "Bonus tahunan manajer adalah 3x gaji pokok.",
				},
			},
			hrChunkID: {
				orgID:       orgA,
				accessLevel: "division_only",
				divisionID:  &divHR,
				detail: ChunkDetailDTO{
					ID:            hrChunkID,
					DocumentID:    uuid.New(),
					DocumentTitle: "SOP Internal HR",
					Version:       "v1.0",
					Content:       "Prosedur evaluasi gaji HR.",
				},
			},
		},
	}

	h := NewHandler(svc)
	r := gin.New()
	protected := r.Group("/api/v1")
	protected.Use(auth.RequireAuth(jwtMgr, loader))
	protected.POST("/chat/ask", h.Ask)
	protected.GET("/chunks/:id", h.GetChunk)

	tokenStaffCS, _ := jwtMgr.GenerateToken(staffCS, orgA, auth.RoleStaff)
	tokenAdminA, _ := jwtMgr.GenerateToken(adminA, orgA, auth.RoleAdmin)
	tokenStaffOrgB, _ := jwtMgr.GenerateToken(staffOrgB, orgB, auth.RoleStaff)

	// 1. Organisasi belum mengatur LLM -> 422 LLM_NOT_CONFIGURED
	askBody, _ := json.Marshal(AskRequest{Question: "Berapa bonus manajer?"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat/ask", bytes.NewReader(askBody))
	req.Header.Set("Authorization", "Bearer "+tokenStaffCS)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 LLM_NOT_CONFIGURED, got %d", rec.Code)
	}
	var errEnv httpx.ErrorEnvelope
	_ = json.Unmarshal(rec.Body.Bytes(), &errEnv)
	if errEnv.Error.Code != httpx.CodeLLMNotConfigured {
		t.Fatalf("expected code %s, got %s", httpx.CodeLLMNotConfigured, errEnv.Error.Code)
	}

	// Aktifkan LLM untuk Org A
	svc.llmConfigured[orgA] = true

	// 2. Staff CS bertanya soal dokumen Manager Only -> Short-circuit Safe Fallback (0 kebocoran & LLM tidak dipanggil!)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/chat/ask", bytes.NewReader(askBody))
	req.Header.Set("Authorization", "Bearer "+tokenStaffCS)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 safe fallback, got %d", rec.Code)
	}
	var askResp AskResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &askResp)
	if askResp.Message.IsGrounded || len(askResp.Message.Citations) != 0 {
		t.Fatalf("expected ungrounded safe fallback for restricted doc, got %+v", askResp.Message)
	}
	if svc.askCalledCount != 0 {
		t.Fatalf("expected LLM not to be called on 0 authorized chunks, called %d times", svc.askCalledCount)
	}

	// 3. Staff CS mencoba mengakses langsung GET /api/v1/chunks/:id milik Manager Only & Divisi HR -> 404 NOT_FOUND
	for _, restrictedID := range []uuid.UUID{managerChunkID, hrChunkID} {
		req = httptest.NewRequest(http.MethodGet, "/api/v1/chunks/"+restrictedID.String(), nil)
		req.Header.Set("Authorization", "Bearer "+tokenStaffCS)
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for staff accessing restricted chunk %s, got %d", restrictedID, rec.Code)
		}
	}

	// 4. User dari Org B mencoba mengakses chunk milik Org A -> 404 NOT_FOUND
	req = httptest.NewRequest(http.MethodGet, "/api/v1/chunks/"+managerChunkID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+tokenStaffOrgB)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for cross-org chunk access, got %d", rec.Code)
	}

	// 5. Admin Org A berhak mendapatkan jawaban & melihat chunk Manager Only -> 200 OK
	req = httptest.NewRequest(http.MethodGet, "/api/v1/chunks/"+managerChunkID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+tokenAdminA)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for Admin A accessing manager_only chunk, got %d", rec.Code)
	}
}
