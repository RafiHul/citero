package httpx

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	CodeBadRequest           = "BAD_REQUEST"
	CodeUnauthorized         = "UNAUTHORIZED"
	CodeForbidden            = "FORBIDDEN"
	CodeNotFound             = "NOT_FOUND"
	CodeConflict             = "CONFLICT"
	CodePayloadTooLarge      = "PAYLOAD_TOO_LARGE"
	CodeValidationError      = "VALIDATION_ERROR"
	CodeLLMNotConfigured     = "LLM_NOT_CONFIGURED"
	CodeTooManyRequests      = "TOO_MANY_REQUESTS"
	CodeAIServiceUnavailable = "AI_SERVICE_UNAVAILABLE"
	CodeInternalError        = "INTERNAL_ERROR"
)

type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details"`
}

func Error(c *gin.Context, status int, code string, message string, details any) {
	if details == nil {
		details = map[string]any{}
	}
	c.AbortWithStatusJSON(status, ErrorEnvelope{
		Error: ErrorBody{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

func BadRequest(c *gin.Context, message string, details any) {
	Error(c, http.StatusBadRequest, CodeBadRequest, message, details)
}

func Unauthorized(c *gin.Context, message string) {
	Error(c, http.StatusUnauthorized, CodeUnauthorized, message, nil)
}

func Forbidden(c *gin.Context, message string) {
	Error(c, http.StatusForbidden, CodeForbidden, message, nil)
}

func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, CodeNotFound, message, nil)
}

func Conflict(c *gin.Context, message string, details any) {
	Error(c, http.StatusConflict, CodeConflict, message, details)
}

func PayloadTooLarge(c *gin.Context, message string) {
	if message == "" {
		message = "Ukuran request melebihi batas maksimal yang diizinkan"
	}
	Error(c, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, message, nil)
}

func ValidationError(c *gin.Context, message string, details any) {
	Error(c, http.StatusUnprocessableEntity, CodeValidationError, message, details)
}

func TooManyRequests(c *gin.Context, message string, retryAfterSeconds int) {
	if retryAfterSeconds < 1 {
		retryAfterSeconds = 1
	}
	c.Header("Retry-After", strconv.Itoa(retryAfterSeconds))
	if message == "" {
		message = "Terlalu banyak permintaan. Silakan coba lagi beberapa saat lagi."
	}
	Error(c, http.StatusTooManyRequests, CodeTooManyRequests, message, map[string]any{
		"retry_after_seconds": retryAfterSeconds,
	})
}

func InternalError(c *gin.Context, message string) {
	if message == "" {
		message = "Terjadi kesalahan internal pada server"
	}
	Error(c, http.StatusInternalServerError, CodeInternalError, message, nil)
}

// LimitJSONBodySize membatasi ukuran body request non-multipart (default 1 MB)
// untuk mencegah serangan memory exhaustion sebelum/selama proses autentikasi.
func LimitJSONBodySize(maxBytes int64) gin.HandlerFunc {
	if maxBytes <= 0 {
		maxBytes = 1 << 20 // 1 MB
	}
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			ct := strings.ToLower(c.GetHeader("Content-Type"))
			if !strings.HasPrefix(ct, "multipart/form-data") {
				c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
			}
		}
		c.Next()
	}
}

// BindJSON men-decode body JSON sekaligus mendeteksi pelanggaran MaxBytesReader (HTTP 413).
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			PayloadTooLarge(c, "Ukuran payload JSON melebihi batas maksimal 1 MB")
			return false
		}
		BadRequest(c, "Format JSON tidak valid", nil)
		return false
	}
	return true
}
