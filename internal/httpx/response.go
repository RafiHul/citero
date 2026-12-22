package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	CodeBadRequest           = "BAD_REQUEST"
	CodeUnauthorized         = "UNAUTHORIZED"
	CodeForbidden            = "FORBIDDEN"
	CodeNotFound             = "NOT_FOUND"
	CodeConflict             = "CONFLICT"
	CodeValidationError      = "VALIDATION_ERROR"
	CodeLLMNotConfigured     = "LLM_NOT_CONFIGURED"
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

func ValidationError(c *gin.Context, message string, details any) {
	Error(c, http.StatusUnprocessableEntity, CodeValidationError, message, details)
}

func InternalError(c *gin.Context, message string) {
	if message == "" {
		message = "Terjadi kesalahan internal pada server"
	}
	Error(c, http.StatusInternalServerError, CodeInternalError, message, nil)
}
