package document

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

	"citero-api/internal/auth"
	"citero-api/internal/httpx"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	svc         DocumentService
	maxUploadMB int64
}

func NewHandler(svc DocumentService, maxUploadMB int64) *Handler {
	if maxUploadMB <= 0 {
		maxUploadMB = 20
	}
	return &Handler{
		svc:         svc,
		maxUploadMB: maxUploadMB,
	}
}

func (h *Handler) ListDocuments(c *gin.Context) {
	actor, ok := auth.GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Authentication is required")
		return
	}

	page, err := parsePositiveIntQuery(c, "page", 1)
	if err != nil {
		httpx.BadRequest(c, "Query parameter 'page' must be a positive integer", nil)
		return
	}
	limit, err := parsePositiveIntQuery(c, "limit", 20)
	if err != nil {
		httpx.BadRequest(c, "Query parameter 'limit' must be a positive integer", nil)
		return
	}

	resp, err := h.svc.ListDocuments(c.Request.Context(), actor.OrgID, ListDocumentsFilter{
		Page:        page,
		Limit:       limit,
		Status:      c.Query("status"),
		AccessLevel: c.Query("access_level"),
		DivisionID:  c.Query("division_id"),
	})
	if err != nil {
		var valErr *httpx.ValidationFault
		if errors.As(err, &valErr) {
			httpx.ValidationError(c, "Invalid filter parameters", valErr.Fields)
			return
		}
		httpx.InternalError(c, "")
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UploadDocument(c *gin.Context) {
	actor, ok := auth.GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Authentication is required")
		return
	}

	maxBodyBytes := (h.maxUploadMB + 1) * 1024 * 1024
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)

	fileHeader, err := c.FormFile("file")
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			httpx.ValidationError(c, "Uploaded file is too large", map[string]string{
				"file": fmt.Sprintf("File size exceeds the %d MB maximum limit", h.maxUploadMB),
			})
			return
		}
		httpx.ValidationError(c, "Document file is required", map[string]string{
			"file": "Multipart field 'file' is required",
		})
		return
	}

	opened, err := fileHeader.Open()
	if err != nil {
		httpx.BadRequest(c, "Failed to read uploaded file", nil)
		return
	}
	defer opened.Close()

	fileBytes, err := io.ReadAll(opened)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			httpx.ValidationError(c, "Uploaded file is too large", map[string]string{
				"file": fmt.Sprintf("File size exceeds the %d MB maximum limit", h.maxUploadMB),
			})
			return
		}
		httpx.BadRequest(c, "Failed to read uploaded file content", nil)
		return
	}

	doc, err := h.svc.UploadDocument(c.Request.Context(), actor, UploadDocumentInput{
		Title:       c.PostForm("title"),
		Version:     c.PostForm("version"),
		AccessLevel: c.PostForm("access_level"),
		DivisionID:  c.PostForm("division_id"),
		Status:      c.PostForm("status"),
		FileName:    fileHeader.Filename,
		ContentType: fileHeader.Header.Get("Content-Type"),
		FileBytes:   fileBytes,
	})
	if err != nil {
		var valErr *httpx.ValidationFault
		if errors.As(err, &valErr) {
			httpx.ValidationError(c, "Document validation failed", valErr.Fields)
			return
		}
		log.Printf("upload document error: %v", err)
		httpx.InternalError(c, "Failed to upload and store document")
		return
	}

	c.JSON(http.StatusCreated, gin.H{"document": doc})
}

func (h *Handler) UpdateDocument(c *gin.Context) {
	actor, ok := auth.GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Authentication is required")
		return
	}

	docID, err := uuid.Parse(c.Param("id"))
	if err != nil || docID == uuid.Nil {
		httpx.BadRequest(c, "Invalid document ID", nil)
		return
	}

	var req UpdateDocumentInput
	if !httpx.BindJSON(c, &req) {
		return
	}

	doc, err := h.svc.UpdateDocument(c.Request.Context(), actor, docID, req)
	if err != nil {
		var valErr *httpx.ValidationFault
		switch {
		case errors.As(err, &valErr):
			httpx.ValidationError(c, "Input validation failed", valErr.Fields)
		case errors.Is(err, ErrDocumentNotFound):
			httpx.NotFound(c, "Document not found")
		default:
			httpx.InternalError(c, "")
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"document": doc})
}

func (h *Handler) DeleteDocument(c *gin.Context) {
	actor, ok := auth.GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Authentication is required")
		return
	}

	docID, err := uuid.Parse(c.Param("id"))
	if err != nil || docID == uuid.Nil {
		httpx.BadRequest(c, "Invalid document ID", nil)
		return
	}

	if err := h.svc.DeleteDocument(c.Request.Context(), actor.OrgID, docID); err != nil {
		if errors.Is(err, ErrDocumentNotFound) {
			httpx.NotFound(c, "Document not found")
			return
		}
		httpx.InternalError(c, "")
		return
	}

	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func parsePositiveIntQuery(c *gin.Context, key string, fallback int) (int, error) {
	raw := c.Query(key)
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return 0, errors.New("invalid positive int")
	}
	return v, nil
}
