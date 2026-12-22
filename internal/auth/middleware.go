package auth

import (
	"context"
	"strings"

	"citero-api/internal/httpx"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const actorContextKey = "citero.auth.actor"

// Actor merepresentasikan identitas pengguna yang sudah diverifikasi fresh dari PostgreSQL.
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

// ActorLoader memuat data user aktif beserta divisinya langsung dari database.
type ActorLoader interface {
	LoadActiveActor(ctx context.Context, userID, orgID uuid.UUID) (*Actor, error)
}

// RequireAuth memvalidasi Bearer JWT dan memuat status aktif + peran + daftar divisi fresh dari DB.
func RequireAuth(jwtMgr *JWTManager, loader ActorLoader) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if authHeader == "" {
			httpx.Unauthorized(c, "Header Authorization wajib disertakan")
			return
		}

		const prefix = "Bearer "
		if len(authHeader) <= len(prefix) || !strings.EqualFold(authHeader[:len(prefix)], prefix) {
			httpx.Unauthorized(c, "Format Authorization harus 'Bearer <token>'")
			return
		}

		tokenStr := strings.TrimSpace(authHeader[len(prefix):])
		claims, err := jwtMgr.ParseToken(tokenStr)
		if err != nil {
			httpx.Unauthorized(c, "Token tidak valid atau sudah kedaluwarsa")
			return
		}

		userID, err := claims.UserID()
		if err != nil {
			httpx.Unauthorized(c, "Token tidak valid")
			return
		}

		actor, err := loader.LoadActiveActor(c.Request.Context(), userID, claims.OrgID)
		if err != nil || actor == nil || !actor.IsActive {
			httpx.Unauthorized(c, "Sesi tidak valid atau akun telah dinonaktifkan")
			return
		}

		c.Set(actorContextKey, actor)
		c.Next()
	}
}

// RequireAdmin memastikan pengguna yang login memiliki peran 'admin' (fresh dari DB).
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, ok := GetActor(c)
		if !ok {
			httpx.Unauthorized(c, "Autentikasi diperlukan")
			return
		}
		if actor.Role != RoleAdmin {
			httpx.Forbidden(c, "Akses ditolak: hanya Admin yang diizinkan")
			return
		}
		c.Next()
	}
}

// GetActor mengambil Actor yang telah disimpan oleh middleware RequireAuth.
func GetActor(c *gin.Context) (*Actor, bool) {
	val, exists := c.Get(actorContextKey)
	if !exists {
		return nil, false
	}
	actor, ok := val.(*Actor)
	return actor, ok && actor != nil
}
