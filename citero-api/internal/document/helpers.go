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
		fields["status"] = "Status filter must be 'draft' or 'published'"
	}

	access := strings.TrimSpace(in.AccessLevel)
	if access != "" && !isValidAccessLevel(access) {
		fields["access_level"] = "Invalid access_level filter"
	}

	var divID *uuid.UUID
	if rawDiv := strings.TrimSpace(in.DivisionID); rawDiv != "" {
		parsed, err := uuid.Parse(rawDiv)
		if err != nil || parsed == uuid.Nil {
			fields["division_id"] = "division_id filter must be a valid UUID"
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
		fields["title"] = "Document title is required (maximum 255 characters)"
	}

	version := strings.TrimSpace(in.Version)
	if version == "" || len(version) > 50 {
		fields["version"] = "Document version is required (maximum 50 characters, e.g., v1.0)"
	}

	accessLevel := strings.TrimSpace(in.AccessLevel)
	if !isValidAccessLevel(accessLevel) {
		fields["access_level"] = "Access level must be 'all_staff', 'division_only', or 'manager_only'"
	}

	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = StatusDraft
	} else if !isValidStatus(status) {
		fields["status"] = "Status must be 'draft' or 'published'"
	}

	var divID *uuid.UUID
	rawDiv := strings.TrimSpace(in.DivisionID)
	if accessLevel == AccessDivisionOnly {
		if rawDiv == "" {
			fields["division_id"] = "Target division is required when access level is 'division_only'"
		} else {
			parsed, err := uuid.Parse(rawDiv)
			if err != nil || parsed == uuid.Nil {
				fields["division_id"] = "division_id must be a valid UUID"
			} else {
				divID = &parsed
			}
		}
	}

	fileName := filepath.Base(strings.TrimSpace(in.FileName))
	fileType, ok := detectAllowedFileType(fileName)
	if fileName == "" || fileName == "." || !ok {
		fields["file"] = "File format must be .pdf, .docx, .txt, or .md"
	} else if len(in.FileBytes) == 0 {
		fields["file"] = "Uploaded document file cannot be empty"
	} else if int64(len(in.FileBytes)) > maxUploadBytes {
		fields["file"] = fmt.Sprintf("File size exceeds the %d MB maximum limit", maxUploadBytes/(1024*1024))
	} else if sigErr := validateFileContentSignature(fileType, in.FileBytes); sigErr != "" {
		fields["file"] = sigErr
	}

	if len(fields) > 0 {
		return nil, httpx.NewValidationFault(fields)
	}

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
			fields["title"] = "Document title is required (maximum 255 characters)"
		} else {
			updates["title"] = title
		}
	}

	if in.Version != nil {
		version := strings.TrimSpace(*in.Version)
		if version == "" || len(version) > 50 {
			fields["version"] = "Document version is required (maximum 50 characters)"
		} else {
			updates["version"] = version
		}
	}

	if in.Status != nil {
		status := strings.TrimSpace(*in.Status)
		if !isValidStatus(status) {
			fields["status"] = "Status must be 'draft' or 'published'"
		} else {
			updates["status"] = status
		}
	}

	effectiveAccess := existing.AccessLevel
	if in.AccessLevel != nil {
		access := strings.TrimSpace(*in.AccessLevel)
		if !isValidAccessLevel(access) {
			fields["access_level"] = "Access level must be 'all_staff', 'division_only', or 'manager_only'"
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
				fields["division_id"] = "division_id must be a valid UUID"
			} else {
				effectiveDiv = &parsed
			}
		}
	}

	if effectiveAccess == AccessDivisionOnly {
		if effectiveDiv == nil {
			fields["division_id"] = "Target division is required when access level is 'division_only'"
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
		return httpx.SingleFieldFault("division_id", "Division was not found in your organization")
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

func validateFileContentSignature(fileType string, data []byte) string {
	switch fileType {
	case "pdf":
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			return "Invalid file content: file is not a valid PDF document"
		}
	case "docx":
		if len(data) < 4 || !bytes.HasPrefix(data, []byte{'P', 'K', 0x03, 0x04}) {
			return "Invalid file content: file is not a valid DOCX document"
		}
	case "txt", "md":
		if bytes.IndexByte(data, 0x00) != -1 || !utf8.Valid(data) {
			return "Plain text and Markdown files must be valid UTF-8 text"
		}
		sniffed := http.DetectContentType(data)
		if !strings.HasPrefix(sniffed, "text/") && sniffed != "application/octet-stream" {
			return "File content does not match plain text or Markdown format"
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
