package ratelimit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"citero-api/internal/auth"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestRateLimitByIPAndByActor(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := NewMemoryStore()

	r := gin.New()
	r.POST("/login", ByIP(store, "auth_login", 2, time.Minute, "Terlalu banyak percobaan login"), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	// 2 request pertama lolos, request ke-3 wajib 429 + Retry-After
	for i := 1; i <= 3; i++ {
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.RemoteAddr = "203.0.113.10:54321"
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if i <= 2 && rec.Code != http.StatusOK {
			t.Fatalf("attempt %d: expected 200, got %d", i, rec.Code)
		}
		if i == 3 {
			if rec.Code != http.StatusTooManyRequests {
				t.Fatalf("attempt 3: expected 429, got %d", rec.Code)
			}
			if rec.Header().Get("Retry-After") == "" {
				t.Fatal("expected Retry-After header on 429 response")
			}
		}
	}

	// IP berbeda tidak ikut terblokir
	otherReq := httptest.NewRequest(http.MethodPost, "/login", nil)
	otherReq.RemoteAddr = "198.51.100.77:54321"
	otherRec := httptest.NewRecorder()
	r.ServeHTTP(otherRec, otherReq)
	if otherRec.Code != http.StatusOK {
		t.Fatalf("expected different IP to pass with 200, got %d", otherRec.Code)
	}
}

func TestByActorOrgQuotaIsolation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := NewMemoryStore()
	orgA := uuid.New()
	orgB := uuid.New()

	injectActor := func(orgID uuid.UUID) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.Set("citero.auth.actor", &auth.Actor{
				UserID:   uuid.New(),
				OrgID:    orgID,
				Role:     auth.RoleStaff,
				IsActive: true,
			})
			c.Next()
		}
	}

	r := gin.New()
	r.POST("/org-a", injectActor(orgA), ByActorOrg(store, "embed_daily", 1, 24*time.Hour, "Kuota harian habis"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	r.POST("/org-b", injectActor(orgB), ByActorOrg(store, "embed_daily", 1, 24*time.Hour, "Kuota harian habis"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	rec1 := httptest.NewRecorder()
	r.ServeHTTP(rec1, httptest.NewRequest(http.MethodPost, "/org-a", nil))
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, httptest.NewRequest(http.MethodPost, "/org-a", nil))
	recB := httptest.NewRecorder()
	r.ServeHTTP(recB, httptest.NewRequest(http.MethodPost, "/org-b", nil))

	if rec1.Code != http.StatusOK || rec2.Code != http.StatusTooManyRequests || recB.Code != http.StatusOK {
		t.Fatalf("unexpected org quota status codes: orgA1=%d orgA2=%d orgB=%d", rec1.Code, rec2.Code, recB.Code)
	}
}

func TestLoginLockoutLifecycle(t *testing.T) {
	store := NewMemoryStore()
	lockout := NewLoginLockout(store, 3, 15*time.Minute)
	ctx := context.Background()

	for i := 1; i <= 3; i++ {
		if err := lockout.RecordFailure(ctx, "203.0.113.5", "klinik-sehat", "budi@klinik.id"); err != nil {
			t.Fatalf("RecordFailure error: %v", err)
		}
	}

	locked, retrySec, err := lockout.Check(ctx, "203.0.113.5", "klinik-sehat", "budi@klinik.id")
	if err != nil || !locked || retrySec <= 0 {
		t.Fatalf("expected locked=true after 3 failures, got locked=%v retrySec=%d err=%v", locked, retrySec, err)
	}

	// Reset setelah sukses login membuka kunci kembali
	if err := lockout.Reset(ctx, "203.0.113.5", "klinik-sehat", "budi@klinik.id"); err != nil {
		t.Fatalf("Reset error: %v", err)
	}
	locked, _, _ = lockout.Check(ctx, "203.0.113.5", "klinik-sehat", "budi@klinik.id")
	if locked {
		t.Fatal("expected locked=false after Reset")
	}
}
