package auth

import (
	"context"
	"strings"

	"citero-api/internal/httpx"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const actorContextKey = "citero.auth.actor"

type Actor struct {
	UserID      uuid.UUID
	OrgID       uuid.UUID
	Name        string
	Email       string
	Role        string
	IsActive    bool
	Divisions   []DivisionDTO
	DivisionIDs []uuid.UUID
}

type ActorLoader interface {
	LoadActiveActor(ctx context.Context, userID, orgID uuid.UUID) (*Actor, error)
}

func RequireAuth(jwtMgr *JWTManager, loader ActorLoader) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if authHeader == "" {
			httpx.Unauthorized(c, "Authorization header is required")
			return
		}

		const prefix = "Bearer "
		if len(authHeader) <= len(prefix) || !strings.EqualFold(authHeader[:len(prefix)], prefix) {
			httpx.Unauthorized(c, "Authorization header must use 'Bearer <token>' format")
			return
		}

		tokenStr := strings.TrimSpace(authHeader[len(prefix):])
		claims, err := jwtMgr.ParseToken(tokenStr)
		if err != nil {
			httpx.Unauthorized(c, "Invalid or expired authentication token")
			return
		}

		userID, err := claims.UserID()
		if err != nil {
			httpx.Unauthorized(c, "Invalid authentication token")
			return
		}

		actor, err := loader.LoadActiveActor(c.Request.Context(), userID, claims.OrgID)
		if err != nil || actor == nil || !actor.IsActive {
			httpx.Unauthorized(c, "Invalid session or deactivated account")
			return
		}

		c.Set(actorContextKey, actor)
		c.Next()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, ok := GetActor(c)
		if !ok {
			httpx.Unauthorized(c, "Authentication is required")
			return
		}
		if actor.Role != RoleAdmin {
			httpx.Forbidden(c, "Access denied: Admin privileges are required")
			return
		}
		c.Next()
	}
}

func GetActor(c *gin.Context) (*Actor, bool) {
	val, exists := c.Get(actorContextKey)
	if !exists {
		return nil, false
	}
	actor, ok := val.(*Actor)
	return actor, ok && actor != nil
}
