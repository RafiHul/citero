package document

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"citero-api/internal/auth"
	"citero-api/internal/httpx"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type cleanListFilter struct {
	page        int
	limit       int
	status      string
	accessLevel string
	divisionID  *uuid.UUID
}

type cleanUploadDoc struct {
	title       string
	version     string
	accessLevel string
	divisionID  *uuid.UUID
	status      string
	fileName    string
	fileType    string
	contentType string
}

func validateListFilter(in ListDocumentsFilter) (*cleanListFilter, error) {
	fields := make(map[string]string)

	status := strings.TrimSpace(in.Status)
	if status != "" && !isValidStatus(status) {
		fields["status"] = "Status filter harus 'draft' atau 'published'"
	}

	access := strings.TrimSpace(in.AccessLevel)
	if access != "" && !isValidAccessLevel(access) {
		fields["access_level"] = "Filter access_level tidak valid"
	}

	var divID *uuid.UUID
	if rawDiv := strings.TrimSpace(in.DivisionID); rawDiv != "" {
		parsed, err := uuid.Parse(rawDiv)
		if err != nil || parsed == uuid.Nil {
			fields["division_id"] = "Filter division_id harus berupa UUID valid"
		} else {
			divID = &parsed
		}
	}

	if len(fields) > 0 {
		return nil, httpx.NewValidationFault(fields)
	}

	return &cleanListFilter{
		page:        in.Page,
		limit:       in.Limit,
		status:      status,
		accessLevel: access,
		divisionID:  divID,
	}, nil
}

func applyDocumentFilters(db *gorm.DB, orgID uuid.UUID, f *cleanListFilter) *gorm.DB {
	q := db.Where("organization_id = ?", orgID)
	if f.status != "" {
		q = q.Where("status = ?", f.status)
	}
	if f.accessLevel != "" {
		q = q.Where("access_level = ?", f.accessLevel)
	}
	if f.divisionID != nil {
		q = q.Where("division_id = ?", *f.divisionID)
	}
	return q
}

func validateUploadInput(in UploadDocumentInput, maxUploadBytes int64) (*cleanUploadDoc, error) {
	fields := make(map[string]string)

	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 255 {
		fields["title"] = "Judul dokumen wajib diisi (maksimal 255 karakter)"
	}

	version := strings.TrimSpace(in.Version)
	if version == "" || len(version) > 50 {
		fields["version"] = "Versi dokumen wajib diisi (maksimal 50 karakter, contoh: v1.0)"
	}

	accessLevel := strings.TrimSpace(in.AccessLevel)
	if !isValidAccessLevel(accessLevel) {
		fields["access_level"] = "Hak akses harus 'all_staff', 'division_only', atau 'manager_only'"
	}

	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = StatusDraft
	} else if !isValidStatus(status) {
		fields["status"] = "Status harus 'draft' atau 'published'"
	}

	var divID *uuid.UUID
	rawDiv := strings.TrimSpace(in.DivisionID)
	if accessLevel == AccessDivisionOnly {
		if rawDiv == "" {
			fields["division_id"] = "Divisi wajib dipilih ketika hak akses adalah 'division_only'"
		} else {
			parsed, err := uuid.Parse(rawDiv)
			if err != nil || parsed == uuid.Nil {
				fields["division_id"] = "division_id harus berupa UUID valid"
			} else {
				divID = &parsed
			}
		}
	}

	fileName := filepath.Base(strings.TrimSpace(in.FileName))
	fileType, ok := detectAllowedFileType(fileName)
	if fileName == "" || fileName == "." || !ok {
		fields["file"] = "Tipe file harus .pdf, .docx, .txt, atau .md"
	} else if len(in.FileBytes) == 0 {
		fields["file"] = "File dokumen tidak boleh kosong"
	} else if int64(len(in.FileBytes)) > maxUploadBytes {
		fields["file"] = fmt.Sprintf("Ukuran file melebihi batas maksimal %d MB", maxUploadBytes/(1024*1024))
	} else if sigErr := validateFileContentSignature(fileType, in.FileBytes); sigErr != "" {
		fields["file"] = sigErr
	}

	if len(fields) > 0 {
		return nil, httpx.NewValidationFault(fields)
	}

	// Content-Type ke S3 selalu ditentukan oleh server berdasarkan tipe yang sudah diverifikasi (tidak mempercayai header klien).
	contentType := defaultMimeType(fileType)

	return &cleanUploadDoc{
		title:       title,
		version:     version,
		accessLevel: accessLevel,
		divisionID:  divID,
		status:      status,
		fileName:    fileName,
		fileType:    fileType,
		contentType: contentType,
	}, nil
}

func buildDocumentUpdates(existing Document, in UpdateDocumentInput) (map[string]any, *uuid.UUID, error) {
	fields := make(map[string]string)
	updates := map[string]any{
		"updated_at": time.Now(),
	}

	if in.Title != nil {
		title := strings.TrimSpace(*in.Title)
		if title == "" || len(title) > 255 {
			fields["title"] = "Judul dokumen wajib diisi (maksimal 255 karakter)"
		} else {
			updates["title"] = title
		}
	}

	if in.Version != nil {
		version := strings.TrimSpace(*in.Version)
		if version == "" || len(version) > 50 {
			fields["version"] = "Versi dokumen wajib diisi (maksimal 50 karakter)"
		} else {
			updates["version"] = version
		}
	}

	if in.Status != nil {
		status := strings.TrimSpace(*in.Status)
		if !isValidStatus(status) {
			fields["status"] = "Status harus 'draft' atau 'published'"
		} else {
			updates["status"] = status
		}
	}

	effectiveAccess := existing.AccessLevel
	if in.AccessLevel != nil {
		access := strings.TrimSpace(*in.AccessLevel)
		if !isValidAccessLevel(access) {
			fields["access_level"] = "Hak akses harus 'all_staff', 'division_only', atau 'manager_only'"
		} else {
			effectiveAccess = access
			updates["access_level"] = access
		}
	}

	effectiveDiv := existing.DivisionID
	if in.DivisionID != nil {
		rawDiv := strings.TrimSpace(*in.DivisionID)
		if rawDiv == "" {
			effectiveDiv = nil
		} else {
			parsed, err := uuid.Parse(rawDiv)
			if err != nil || parsed == uuid.Nil {
				fields["division_id"] = "division_id harus berupa UUID valid"
			} else {
				effectiveDiv = &parsed
			}
		}
	}

	if effectiveAccess == AccessDivisionOnly {
		if effectiveDiv == nil {
			fields["division_id"] = "Divisi wajib dipilih ketika hak akses adalah 'division_only'"
		} else {
			updates["division_id"] = *effectiveDiv
		}
	} else {
		effectiveDiv = nil
		updates["division_id"] = nil
	}

	if len(fields) > 0 {
		return nil, nil, httpx.NewValidationFault(fields)
	}

	return updates, effectiveDiv, nil
}

func verifyDivisionInOrg(db *gorm.DB, orgID, divID uuid.UUID) error {
	var count int64
	if err := db.Model(&auth.Division{}).
		Where("organization_id = ? AND id = ?", orgID, divID).
		Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return httpx.SingleFieldFault("division_id", "Divisi tidak ditemukan di organisasi Anda")
	}
	return nil
}

func loadDocumentWithDivision(db *gorm.DB, orgID, docID uuid.UUID) (Document, error) {
	var doc Document
	err := db.Preload("Division").
		Where("id = ? AND organization_id = ?", docID, orgID).
		First(&doc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Document{}, ErrDocumentNotFound
	}
	return doc, err
}

func toDocumentDTO(d Document) DocumentDTO {
	var divDTO *auth.DivisionDTO
	if d.Division != nil && d.Division.ID != uuid.Nil {
		divDTO = &auth.DivisionDTO{
			ID:   d.Division.ID,
			Name: d.Division.Name,
		}
	}

	return DocumentDTO{
		ID:             d.ID,
		Title:          d.Title,
		Version:        d.Version,
		AccessLevel:    d.AccessLevel,
		Division:       divDTO,
		Status:         d.Status,
		IndexingStatus: d.IndexingStatus,
		IndexingError:  d.IndexingError,
		FileName:       d.FileName,
		FileType:       d.FileType,
		UpdatedAt:      d.UpdatedAt,
	}
}

func detectAllowedFileType(fileName string) (string, bool) {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(fileName), "."))
	switch ext {
	case "pdf", "docx", "txt", "md":
		return ext, true
	default:
		return "", false
	}
}

func defaultMimeType(fileType string) string {
	switch fileType {
	case "pdf":
		return "application/pdf"
	case "docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case "md":
		return "text/markdown; charset=utf-8"
	default:
		return "text/plain; charset=utf-8"
	}
}

// validateFileContentSignature memeriksa magic bytes / encoding isi file agar cocok dengan ekstensinya.
func validateFileContentSignature(fileType string, data []byte) string {
	switch fileType {
	case "pdf":
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			return "Isi file tidak valid: bukan dokumen PDF yang sah"
		}
	case "docx":
		// DOCX adalah arsip OpenXML berbasis ZIP ("PK\x03\x04")
		if len(data) < 4 || !bytes.HasPrefix(data, []byte{'P', 'K', 0x03, 0x04}) {
			return "Isi file tidak valid: bukan dokumen DOCX yang sah"
		}
	case "txt", "md":
		if bytes.IndexByte(data, 0x00) != -1 || !utf8.Valid(data) {
			return "Isi file teks/markdown wajib berformat teks UTF-8 yang valid"
		}
		sniffed := http.DetectContentType(data)
		if !strings.HasPrefix(sniffed, "text/") && sniffed != "application/octet-stream" {
			return "Isi file tidak cocok dengan format teks/markdown"
		}
	}
	return ""
}

func isValidAccessLevel(v string) bool {
	return v == AccessAllStaff || v == AccessDivisionOnly || v == AccessManagerOnly
}

func isValidStatus(v string) bool {
	return v == StatusDraft || v == StatusPublished
}
