package settings

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"citero-api/internal/auth"
	"citero-api/internal/crypto"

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
	cipher    *crypto.Cipher
	store     map[uuid.UUID]OrganizationLLMSetting
	urlPolicy URLPolicy
}

func newInMemorySettingsService(cipher *crypto.Cipher, policy URLPolicy) *inMemorySettingsService {
	return &inMemorySettingsService{
		cipher:    cipher,
		store:     make(map[uuid.UUID]OrganizationLLMSetting),
		urlPolicy: policy,
	}
}

func (m *inMemorySettingsService) GetLLMSettings(_ context.Context, orgID uuid.UUID) (*LLMSettingsResponse, error) {
	row, ok := m.store[orgID]
	if !ok {
		return &LLMSettingsResponse{IsConfigured: false, Settings: nil}, nil
	}
	return toMaskedResponse(m.cipher, row)
}

func (m *inMemorySettingsService) UpsertLLMSettings(ctx context.Context, actor *auth.Actor, in UpsertLLMSettingsInput) (*LLMSettingsResponse, error) {
	clean, err := validateUpsertInput(ctx, in, m.urlPolicy)
	if err != nil {
		return nil, err
	}

	var existingPtr *OrganizationLLMSetting
	if ex, ok := m.store[actor.OrgID]; ok {
		existingPtr = &ex
	}

	encKey, err := resolveEncryptedAPIKey(m.cipher, existingPtr, clean.apiKey)
	if err != nil {
		return nil, err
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

	return m.GetLLMSettings(ctx, actor.OrgID)
}

func (m *inMemorySettingsService) GetDecryptedLLMConfig(ctx context.Context, orgID uuid.UUID) (*DecryptedLLMConfig, error) {
	row, ok := m.store[orgID]
	if !ok {
		return nil, ErrLLMNotConfigured
	}
	if msg := validateSafeLLMBaseURL(ctx, row.BaseURL, m.urlPolicy); msg != "" {
		return nil, ErrUnsafeLLMBaseURL
	}
	return toDecryptedConfig(m.cipher, row)
}

func testURLPolicy(requireHTTPS bool, hostMap map[string][]netip.Addr) URLPolicy {
	return URLPolicy{
		RequireHTTPS:      requireHTTPS,
		AllowPrivateHosts: false,
		ResolveHost: func(_ context.Context, host string) ([]netip.Addr, error) {
			ips, ok := hostMap[host]
			if !ok {
				return nil, errors.New("nxdomain")
			}
			return ips, nil
		},
	}
}

func TestLLMSettingsEncryptionMaskingAndRBAC(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtMgr, _ := auth.NewJWTManager("super-secret-jwt-key-minimal-16-chars", time.Hour)
	cipher, _ := crypto.NewCipher([]byte("0123456789abcdef0123456789abcdef"))

	dnsRecords := map[string][]netip.Addr{
		"openrouter.ai": {netip.MustParseAddr("104.18.2.1")},
	}
	policy := testURLPolicy(true, dnsRecords)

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

	svc := newInMemorySettingsService(cipher, policy)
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
	if !saved.IsConfigured || saved.Settings == nil || saved.Settings.APIKeyMasked != "sk-or-••••1234" {
		t.Fatalf("unexpected saved settings: %+v", saved)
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

func TestSSRFProtectionAndDNSRebindingDefense(t *testing.T) {
	dnsRecords := map[string][]netip.Addr{
		"api.openai.com":   {netip.MustParseAddr("104.18.6.192")},
		"rebind.evil.test": {netip.MustParseAddr("169.254.169.254")},
		"corp.evil.test":   {netip.MustParseAddr("10.0.0.42")},
	}
	prodPolicy := testURLPolicy(true, dnsRecords)

	ssrfPayloads := []string{
		"http://api.openai.com/v1",                        // HTTP ditolak di production
		"https://localhost:4111/v1",                       // localhost
		"https://mastra.internal/v1",                      // .internal
		"https://metadata.google.internal/computeMetadata",// GCP metadata
		"https://127.0.0.1:8080/v1",                       // IPv4 loopback
		"https://[::1]:8080/v1",                           // IPv6 loopback
		"https://169.254.169.254/latest/meta-data",        // AWS/Cloud IMDS link-local
		"https://[::ffff:169.254.169.254]/v1",             // IPv4-mapped IPv6 IMDS bypass attempt
		"https://10.0.0.5/v1",                             // RFC1918 10/8
		"https://172.16.5.1/v1",                           // RFC1918 172.16/12
		"https://192.168.1.1/v1",                          // RFC1918 192.168/16
		"https://100.64.0.1/v1",                           // CGNAT 100.64/10
		"https://0.0.0.0/v1",                              // Unspecified
		"https://user:pass@api.openai.com/v1",             // Embedded credentials
		"https://rebind.evil.test/v1",                     // Domain resolving to 169.254.169.254
		"https://corp.evil.test/v1",                       // Domain resolving to 10.0.0.42
	}

	for _, unsafeURL := range ssrfPayloads {
		msg := validateSafeLLMBaseURL(context.Background(), unsafeURL, prodPolicy)
		if msg == "" {
			t.Errorf("SECURITY FAILURE: expected SSRF payload %q to be blocked, but it passed!", unsafeURL)
		}
	}

	// Public HTTPS URL lolos
	if msg := validateSafeLLMBaseURL(context.Background(), "https://api.openai.com/v1", prodPolicy); msg != "" {
		t.Fatalf("expected valid public HTTPS URL to pass, got error: %s", msg)
	}

	// Simulasi DNS Rebinding: saat PUT awal menunjuk IP publik, lalu saat Ask berubah ke 169.254.169.254
	cipher, _ := crypto.NewCipher([]byte("0123456789abcdef0123456789abcdef"))
	dnsRecords["dynamic.llm.test"] = []netip.Addr{netip.MustParseAddr("104.18.6.192")}
	svc := newInMemorySettingsService(cipher, prodPolicy)

	orgID := uuid.New()
	actor := &auth.Actor{UserID: uuid.New(), OrgID: orgID, Role: auth.RoleAdmin}
	_, err := svc.UpsertLLMSettings(context.Background(), actor, UpsertLLMSettingsInput{
		BaseURL:   "https://dynamic.llm.test/v1",
		APIKey:    "sk-test-1234567890abcdef",
		ModelName: "gpt-4o-mini",
	})
	if err != nil {
		t.Fatalf("expected initial save with public DNS to succeed, got %v", err)
	}

	// DNS berubah ke IP metadata internal sebelum chat/ask dipanggil
	dnsRecords["dynamic.llm.test"] = []netip.Addr{netip.MustParseAddr("169.254.169.254")}
	if _, err := svc.GetDecryptedLLMConfig(context.Background(), orgID); !errors.Is(err, ErrUnsafeLLMBaseURL) {
		t.Fatalf("expected time-of-use DNS rebinding check to block with ErrUnsafeLLMBaseURL, got %v", err)
	}
}
