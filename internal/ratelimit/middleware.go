package ratelimit

import (
	"fmt"
	"log"
	"math"
	"net/http"
	"time"

	"citero-api/internal/auth"
	"citero-api/internal/httpx"

	"github.com/gin-gonic/gin"
)

// ByIP membatasi laju request berdasarkan IP klien (misal untuk login dan register-org).
func ByIP(store Store, scope string, limit int64, window time.Duration, message string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if ip == "" {
			ip = "unknown"
		}
		key := fmt.Sprintf("ip:%s:%s", scope, ip)
		enforceLimit(c, store, key, limit, window, message)
	}
}

// ByActorUser membatasi laju request berdasarkan user_id yang sedang login (misal untuk chat/ask).
func ByActorUser(store Store, scope string, limit int64, window time.Duration, message string) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, ok := auth.GetActor(c)
		if !ok {
			httpx.Unauthorized(c, "Autentikasi diperlukan")
			return
		}
		key := fmt.Sprintf("user:%s:%s", scope, actor.UserID.String())
		enforceLimit(c, store, key, limit, window, message)
	}
}

// ByActorOrg membatasi laju request atau kuota harian berdasarkan organization_id (misal upload & kuota embedding harian).
func ByActorOrg(store Store, scope string, limit int64, window time.Duration, message string) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, ok := auth.GetActor(c)
		if !ok {
			httpx.Unauthorized(c, "Autentikasi diperlukan")
			return
		}
		key := fmt.Sprintf("org:%s:%s", scope, actor.OrgID.String())
		enforceLimit(c, store, key, limit, window, message)
	}
}

func enforceLimit(
	c *gin.Context,
	store Store,
	key string,
	limit int64,
	window time.Duration,
	message string,
) {
	if store == nil || limit <= 0 {
		c.Next()
		return
	}

	allowed, retryAfter, err := store.Allow(c.Request.Context(), key, limit, window)
	if err != nil {
		log.Printf("ratelimit store error pada key %q: %v", key, err)
		httpx.Error(c, http.StatusServiceUnavailable, httpx.CodeInternalError, "Layanan proteksi trafik sedang tidak tersedia", nil)
		return
	}

	if !allowed {
		secs := int(math.Ceil(retryAfter.Seconds()))
		if secs < 1 {
			secs = 1
		}
		httpx.TooManyRequests(c, message, secs)
		return
	}

	c.Next()
}
