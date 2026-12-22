package document

import (
	"errors"
	"fmt"
	"io"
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
		httpx.Unauthorized(c, "Autentikasi diperlukan")
		return
	}

	page, err := parsePositiveIntQuery(c, "page", 1)
	if err != nil {
		httpx.BadRequest(c, "Parameter 'page' harus berupa angka bulat positif", nil)
		return
	}
	limit, err := parsePositiveIntQuery(c, "limit", 20)
	if err != nil {
		httpx.BadRequest(c, "Parameter 'limit' harus berupa angka bulat positif", nil)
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
			httpx.ValidationError(c, "Parameter filter tidak valid", valErr.Fields)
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
		httpx.Unauthorized(c, "Autentikasi diperlukan")
		return
	}

	// Batasi pembacaan body HTTP agar file raksasa tidak membebani memori server (+1 MB overhead form fields)
	maxBodyBytes := (h.maxUploadMB + 1) * 1024 * 1024
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)

	fileHeader, err := c.FormFile("file")
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			httpx.ValidationError(c, "Ukuran file terlalu besar", map[string]string{
				"file": fmt.Sprintf("Ukuran file melebihi batas maksimal %d MB", h.maxUploadMB),
			})
			return
		}
		httpx.ValidationError(c, "File dokumen wajib diunggah", map[string]string{
			"file": "Field 'file' wajib disertakan pada multipart/form-data",
		})
		return
	}

	opened, err := fileHeader.Open()
	if err != nil {
		httpx.BadRequest(c, "Gagal membaca file yang diunggah", nil)
		return
	}
	defer opened.Close()

	fileBytes, err := io.ReadAll(opened)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			httpx.ValidationError(c, "Ukuran file terlalu besar", map[string]string{
				"file": fmt.Sprintf("Ukuran file melebihi batas maksimal %d MB", h.maxUploadMB),
			})
			return
		}
		httpx.BadRequest(c, "Gagal membaca isi file", nil)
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
			httpx.ValidationError(c, "Validasi dokumen gagal", valErr.Fields)
			return
		}
		httpx.InternalError(c, "Gagal mengunggah dan menyimpan dokumen")
		return
	}

	c.JSON(http.StatusCreated, gin.H{"document": doc})
}

func (h *Handler) UpdateDocument(c *gin.Context) {
	actor, ok := auth.GetActor(c)
	if !ok {
		httpx.Unauthorized(c, "Autentikasi diperlukan")
		return
	}

	docID, err := uuid.Parse(c.Param("id"))
	if err != nil || docID == uuid.Nil {
		httpx.BadRequest(c, "ID dokumen tidak valid", nil)
		return
	}

	var req UpdateDocumentInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "Format JSON tidak valid", nil)
		return
	}

	doc, err := h.svc.UpdateDocument(c.Request.Context(), actor, docID, req)
	if err != nil {
		var valErr *httpx.ValidationFault
		switch {
		case errors.As(err, &valErr):
			httpx.ValidationError(c, "Validasi input gagal", valErr.Fields)
		case errors.Is(err, ErrDocumentNotFound):
			httpx.NotFound(c, "Dokumen tidak ditemukan")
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
		httpx.Unauthorized(c, "Autentikasi diperlukan")
		return
	}

	docID, err := uuid.Parse(c.Param("id"))
	if err != nil || docID == uuid.Nil {
		httpx.BadRequest(c, "ID dokumen tidak valid", nil)
		return
	}

	if err := h.svc.DeleteDocument(c.Request.Context(), actor.OrgID, docID); err != nil {
		if errors.Is(err, ErrDocumentNotFound) {
			httpx.NotFound(c, "Dokumen tidak ditemukan")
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
