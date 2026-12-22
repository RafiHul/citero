package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"citero-api/internal/httpx"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type fakeAuthService struct {
	actor *Actor
	orgs  map[string]OrganizationDTO
}

func newFakeAuthService() *fakeAuthService {
	return &fakeAuthService{
		orgs: make(map[string]OrganizationDTO),
	}
}

func (f *fakeAuthService) LoadActiveActor(_ context.Context, userID, orgID uuid.UUID) (*Actor, error) {
	if f.actor == nil || f.actor.UserID != userID || f.actor.OrgID != orgID {
		return nil, ErrNotFound
	}
	return f.actor, nil
}

func (f *fakeAuthService) RegisterOrg(_ context.Context, in RegisterOrgInput) (*AuthResponse, error) {
	if in.OrganizationSlug == "taken-slug" {
		return nil, ErrSlugTaken
	}
	if in.OrganizationSlug == "" {
		return nil, &ValidationFault{Fields: map[string]string{"organization_slug": "wajib diisi"}}
	}
	orgID := uuid.New()
	userID := uuid.New()
	return &AuthResponse{
		Token:        "fake-jwt-token",
		Organization: OrganizationDTO{ID: orgID, Name: in.OrganizationName, Slug: in.OrganizationSlug},
		User:         AuthUserDTO{ID: userID, Name: in.AdminName, Email: in.Email, Role: RoleAdmin, Divisions: []DivisionDTO{}},
	}, nil
}

func (f *fakeAuthService) Login(_ context.Context, in LoginInput) (*AuthResponse, error) {
	if in.Password == "wrong" {
		return nil, ErrInvalidCredentials
	}
	if in.Email == "inactive@example.com" {
		return nil, ErrAccountInactive
	}
	return &AuthResponse{
		Token:        "fake-jwt-token",
		Organization: OrganizationDTO{ID: uuid.New(), Name: "Test Org", Slug: in.OrganizationSlug},
		User:         AuthUserDTO{ID: uuid.New(), Name: "Budi", Email: in.Email, Role: RoleAdmin, Divisions: []DivisionDTO{}},
	}, nil
}

func (f *fakeAuthService) GetMe(_ context.Context, actor *Actor) (*MeResponse, error) {
	return &MeResponse{
		User: MeUserDTO{
			ID:        actor.UserID,
			Name:      actor.Name,
			Email:     actor.Email,
			Role:      actor.Role,
			IsActive:  actor.IsActive,
			Divisions: actor.Divisions,
		},
		Organization: MeOrganizationDTO{
			ID:            actor.OrgID,
			Name:          "Klinik Sehat Sentosa",
			Slug:          "klinik-sehat-sentosa",
			LLMConfigured: false,
		},
	}, nil
}

func setupTestRouter(jwtMgr *JWTManager, svc AuthService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewHandler(svc)

	v1 := r.Group("/api/v1")
	v1.POST("/auth/register-org", h.RegisterOrg)
	v1.POST("/auth/login", h.Login)

	protected := v1.Group("")
	protected.Use(RequireAuth(jwtMgr, svc))
	protected.GET("/me", h.Me)

	adminOnly := protected.Group("/admin-test")
	adminOnly.Use(RequireAdmin())
	adminOnly.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	return r
}

func TestRegisterAndLoginHandlers(t *testing.T) {
	jwtMgr, _ := NewJWTManager("super-secret-jwt-key-minimal-16-chars", time.Hour)
	svc := newFakeAuthService()
	r := setupTestRouter(jwtMgr, svc)

	// 1. Register Org 201
	body, _ := json.Marshal(RegisterOrgInput{
		OrganizationName: "Klinik Sehat",
		OrganizationSlug: "klinik-sehat",
		AdminName:        "Budi",
		Email:            "budi@klinik.id",
		Password:         "StrongPass123!",
	})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/register-org", bytes.NewReader(body)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 2. Duplicate slug -> 409 CONFLICT
	dupBody, _ := json.Marshal(RegisterOrgInput{
		OrganizationName: "Klinik Lain",
		OrganizationSlug: "taken-slug",
		AdminName:        "Budi",
		Email:            "budi@klinik.id",
		Password:         "StrongPass123!",
	})
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/register-org", bytes.NewReader(dupBody)))
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rec.Code)
	}

	// 3. Inactive login -> 403 FORBIDDEN
	inactiveBody, _ := json.Marshal(LoginInput{
		OrganizationSlug: "klinik-sehat",
		Email:            "inactive@example.com",
		Password:         "StrongPass123!",
	})
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(inactiveBody)))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for inactive user, got %d", rec.Code)
	}
}

func TestRequireAuthAndRequireAdminMiddleware(t *testing.T) {
	jwtMgr, _ := NewJWTManager("super-secret-jwt-key-minimal-16-chars", time.Hour)
	svc := newFakeAuthService()
	r := setupTestRouter(jwtMgr, svc)

	userID := uuid.New()
	orgID := uuid.New()

	// Missing Authorization header -> 401
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/me", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rec.Code)
	}

	// Staff token accessing /me -> 200, accessing /admin-test/ping -> 403 FORBIDDEN
	staffToken, _ := jwtMgr.GenerateToken(userID, orgID, RoleStaff)
	svc.actor = &Actor{
		UserID:    userID,
		OrgID:     orgID,
		Name:      "Siti",
		Email:     "siti@klinik.id",
		Role:      RoleStaff,
		IsActive:  true,
		Divisions: []DivisionDTO{},
	}

	reqMe := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	reqMe.Header.Set("Authorization", "Bearer "+staffToken)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqMe)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /me, got %d", rec.Code)
	}

	reqAdmin := httptest.NewRequest(http.MethodGet, "/api/v1/admin-test/ping", nil)
	reqAdmin.Header.Set("Authorization", "Bearer "+staffToken)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqAdmin)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on admin endpoint for staff, got %d", rec.Code)
	}

	var errEnv httpx.ErrorEnvelope
	_ = json.Unmarshal(rec.Body.Bytes(), &errEnv)
	if errEnv.Error.Code != httpx.CodeForbidden {
		t.Fatalf("expected FORBIDDEN code, got %s", errEnv.Error.Code)
	}

	// Deactivated user with still-unexpired JWT -> immediately rejected 401!
	svc.actor.IsActive = false
	reqDeactivated := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	reqDeactivated.Header.Set("Authorization", "Bearer "+staffToken)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqDeactivated)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 immediately after account deactivation, got %d", rec.Code)
	}
}
