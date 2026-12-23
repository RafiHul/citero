package httpx

import "github.com/gin-gonic/gin"

// SecurityHeadersMiddleware memasang header pengaman standar pada seluruh respons API.
func SecurityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Next()
	}
}
