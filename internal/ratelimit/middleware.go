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

func ByActorUser(store Store, scope string, limit int64, window time.Duration, message string) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, ok := auth.GetActor(c)
		if !ok {
			httpx.Unauthorized(c, "Authentication is required")
			return
		}
		key := fmt.Sprintf("user:%s:%s", scope, actor.UserID.String())
		enforceLimit(c, store, key, limit, window, message)
	}
}

func ByActorOrg(store Store, scope string, limit int64, window time.Duration, message string) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, ok := auth.GetActor(c)
		if !ok {
			httpx.Unauthorized(c, "Authentication is required")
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
		log.Printf("ratelimit store error on key %q: %v", key, err)
		httpx.Error(c, http.StatusServiceUnavailable, httpx.CodeInternalError, "Traffic protection service is temporarily unavailable", nil)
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
