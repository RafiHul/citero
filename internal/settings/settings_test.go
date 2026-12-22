package settings

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"citero-api/internal/auth"
	"citero-api/internal/crypto"
	"citero-api/internal/httpx"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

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

type inMemorySettingsService struct {
	cipher *crypto.Cipher
	store  map[uuid.UUID]OrganizationLLMSetting
}

func newInMemorySettingsService(cipher *crypto.Cipher) *inMemorySettingsService {
	return &inMemorySettingsService{
		cipher: cipher,
		store:  make(map[uuid.UUID]OrganizationLLMSetting),
	}
}

func (m *inMemorySettingsService) GetLLMSettings(_ context.Context, orgID uuid.UUID) (*LLMSettingsResponse, error) {
	row, ok := m.store[orgID]
	if !ok {
		return &LLMSettingsResponse{IsConfigured: false, Settings: nil}, nil
	}
	plain, err := m.cipher.Decrypt(row.APIKeyEncrypted)
	if err != nil {
		return nil, err
	}
	return &LLMSettingsResponse{
		IsConfigured: true,
		Settings: &LLMSettingsDTO{
			BaseURL:      row.BaseURL,
			APIKeyMasked: crypto.MaskAPIKey(plain),
			ModelName:    row.ModelName,
			Temperature:  row.Temperature,
			MaxTokens:    row.MaxTokens,
			UpdatedAt:    row.UpdatedAt,
		},
	}, nil
}

func (m *inMemorySettingsService) UpsertLLMSettings(_ context.Context, actor *auth.Actor, in UpsertLLMSettingsInput) (*LLMSettingsResponse, error) {
	clean, err := validateUpsertInput(in)
	if err != nil {
		return nil, err
	}

	existing, exists := m.store[actor.OrgID]
	if !exists && clean.apiKey == "" {
		return nil, httpx.SingleFieldFault("api_key", "API Key wajib diisi saat pengaturan pertama kali")
	}

	encKey := existing.APIKeyEncrypted
	if clean.apiKey != "" {
		enc, err := m.cipher.Encrypt(clean.apiKey)
		if err != nil {
			return nil, err
		}
		encKey = enc
	}

	row := OrganizationLLMSetting{
		OrganizationID:  actor.OrgID,
		BaseURL:         clean.baseURL,
		APIKeyEncrypted: encKey,
		ModelName:       clean.modelName,
		Temperature:     clean.temperature,
		MaxTokens:       clean.maxTokens,
		UpdatedAt:       time.Now(),
	}
	m.store[actor.OrgID] = row

	return m.GetLLMSettings(context.Background(), actor.OrgID)
}

func (m *inMemorySettingsService) GetDecryptedLLMConfig(_ context.Context, orgID uuid.UUID) (*DecryptedLLMConfig, error) {
	row, ok := m.store[orgID]
	if !ok {
		return nil, ErrLLMNotConfigured
	}
	plain, err := m.cipher.Decrypt(row.APIKeyEncrypted)
	if err != nil {
		return nil, err
	}
	return &DecryptedLLMConfig{
		BaseURL:     row.BaseURL,
		APIKey:      plain,
		ModelName:   row.ModelName,
		Temperature: row.Temperature,
		MaxTokens:   row.MaxTokens,
	}, nil
}

func TestLLMSettingsEncryptionMaskingAndRBAC(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtMgr, _ := auth.NewJWTManager("super-secret-jwt-key-minimal-16-chars", time.Hour)
	cipher, _ := crypto.NewCipher([]byte("0123456789abcdef0123456789abcdef"))

	orgA := uuid.New()
	orgB := uuid.New()
	adminA := uuid.New()
	staffA := uuid.New()
	adminB := uuid.New()

	loader := &fakeActorLoader{
		actors: map[uuid.UUID]*auth.Actor{
			adminA: {UserID: adminA, OrgID: orgA, Role: auth.RoleAdmin, IsActive: true},
			staffA: {UserID: staffA, OrgID: orgA, Role: auth.RoleStaff, IsActive: true},
			adminB: {UserID: adminB, OrgID: orgB, Role: auth.RoleAdmin, IsActive: true},
		},
	}

	svc := newInMemorySettingsService(cipher)
	h := NewHandler(svc)

	r := gin.New()
	admin := r.Group("/api/v1")
	admin.Use(auth.RequireAuth(jwtMgr, loader), auth.RequireAdmin())
	admin.GET("/settings/llm", h.GetLLM)
	admin.PUT("/settings/llm", h.PutLLM)

	tokenAdminA, _ := jwtMgr.GenerateToken(adminA, orgA, auth.RoleAdmin)
	tokenStaffA, _ := jwtMgr.GenerateToken(staffA, orgA, auth.RoleStaff)
	tokenAdminB, _ := jwtMgr.GenerateToken(adminB, orgB, auth.RoleAdmin)

	// 1. Staff ditolak 403
	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings/llm", nil)
	req.Header.Set("Authorization", "Bearer "+tokenStaffA)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for staff, got %d", rec.Code)
	}

	// 2. Sebelum diatur -> is_configured: false, settings: null
	req = httptest.NewRequest(http.MethodGet, "/api/v1/settings/llm", nil)
	req.Header.Set("Authorization", "Bearer "+tokenAdminA)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var initial LLMSettingsResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &initial)
	if initial.IsConfigured || initial.Settings != nil {
		t.Fatalf("expected unconfigured response, got %+v", initial)
	}

	// 3. Konfigurasi pertama tanpa api_key -> 422
	noKeyBody, _ := json.Marshal(UpsertLLMSettingsInput{
		BaseURL:   "https://openrouter.ai/api/v1",
		ModelName: "openai/gpt-4o-mini",
	})
	req = httptest.NewRequest(http.MethodPut, "/api/v1/settings/llm", bytes.NewReader(noKeyBody))
	req.Header.Set("Authorization", "Bearer "+tokenAdminA)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 when initial api_key is empty, got %d", rec.Code)
	}

	// 4. Konfigurasi valid -> disimpan terenkripsi & dikembalikan masked
	rawSecretKey := "sk-or-v1-secret-token-99881234"
	validBody, _ := json.Marshal(UpsertLLMSettingsInput{
		BaseURL:   "https://openrouter.ai/api/v1/",
		APIKey:    rawSecretKey,
		ModelName: "openai/gpt-4o-mini",
	})
	req = httptest.NewRequest(http.MethodPut, "/api/v1/settings/llm", bytes.NewReader(validBody))
	req.Header.Set("Authorization", "Bearer "+tokenAdminA)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 saving settings, got %d (%s)", rec.Code, rec.Body.String())
	}

	if strings.Contains(rec.Body.String(), rawSecretKey) {
		t.Fatal("SECURITY LEAK: response body contained raw API key!")
	}
	if svc.store[orgA].APIKeyEncrypted == rawSecretKey {
		t.Fatal("SECURITY LEAK: stored API key was not encrypted!")
	}

	var saved LLMSettingsResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &saved)
	if !saved.IsConfigured || saved.Settings == nil {
		t.Fatal("expected configured settings")
	}
	if saved.Settings.APIKeyMasked != "sk-or-••••1234" {
		t.Fatalf("expected masked key 'sk-or-••••1234', got %q", saved.Settings.APIKeyMasked)
	}
	if saved.Settings.BaseURL != "https://openrouter.ai/api/v1" {
		t.Fatalf("expected trimmed base_url, got %q", saved.Settings.BaseURL)
	}

	// 5. Update model_name dengan api_key kosong -> tetap memakai key terenkripsi sebelumnya
	updateModelBody, _ := json.Marshal(UpsertLLMSettingsInput{
		BaseURL:   "https://openrouter.ai/api/v1",
		APIKey:    "",
		ModelName: "openai/gpt-4.1-mini",
	})
	req = httptest.NewRequest(http.MethodPut, "/api/v1/settings/llm", bytes.NewReader(updateModelBody))
	req.Header.Set("Authorization", "Bearer "+tokenAdminA)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 updating model without re-sending api_key, got %d", rec.Code)
	}
	decCfg, err := svc.GetDecryptedLLMConfig(context.Background(), orgA)
	if err != nil || decCfg.APIKey != rawSecretKey || decCfg.ModelName != "openai/gpt-4.1-mini" {
		t.Fatalf("unexpected decrypted config after partial update: %+v (err=%v)", decCfg, err)
	}

	// 6. Isolasi Multi-Tenant: Org B tetap unconfigured
	req = httptest.NewRequest(http.MethodGet, "/api/v1/settings/llm", nil)
	req.Header.Set("Authorization", "Bearer "+tokenAdminB)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	var orgBResp LLMSettingsResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &orgBResp)
	if orgBResp.IsConfigured {
		t.Fatal("expected Org B to remain unconfigured")
	}
}
