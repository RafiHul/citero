package document

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"citero-api/internal/auth"
	"citero-api/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type fakeActorLoader struct {
	actors map[uuid.UUID]*auth.Actor
}

func (f *fakeActorLoader) LoadActiveActor(_ context.Context, userID, orgID uuid.UUID) (*auth.Actor, error) {
	a, ok := f.actors[userID]
	if !ok || a.OrgID != orgID {
		return nil, auth.ErrNotFound
	}
	return a, nil
}

type fakeS3Storage struct {
	mu           sync.Mutex
	objects      map[string][]byte
	contentTypes map[string]string
}

func newFakeS3Storage() *fakeS3Storage {
	return &fakeS3Storage{
		objects:      make(map[string][]byte),
		contentTypes: make(map[string]string),
	}
}

func (s *fakeS3Storage) Upload(_ context.Context, key string, contentType string, body io.Reader, _ int64) error {
	b, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.objects[key] = b
	s.contentTypes[key] = contentType
	s.mu.Unlock()
	return nil
}

func (s *fakeS3Storage) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	delete(s.objects, key)
	s.mu.Unlock()
	return nil
}

type inMemoryDocService struct {
	store          *fakeS3Storage
	maxUploadBytes int64
	docs           map[uuid.UUID]map[uuid.UUID]Document
}

func newInMemoryDocService(store *fakeS3Storage, maxMB int64) *inMemoryDocService {
	return &inMemoryDocService{
		store:          store,
		maxUploadBytes: maxMB * 1024 * 1024,
		docs:           make(map[uuid.UUID]map[uuid.UUID]Document),
	}
}

func (m *inMemoryDocService) ListDocuments(_ context.Context, orgID uuid.UUID, filter ListDocumentsFilter) (*ListDocumentsResponse, error) {
	if _, err := validateListFilter(filter); err != nil {
		return nil, err
	}
	orgDocs := m.docs[orgID]
	out := make([]DocumentDTO, 0, len(orgDocs))
	for _, d := range orgDocs {
		out = append(out, toDocumentDTO(d))
	}
	return &ListDocumentsResponse{
		Documents: out,
		Meta:      PaginationMeta{Page: 1, Limit: 20, Total: int64(len(out))},
	}, nil
}

func (m *inMemoryDocService) UploadDocument(ctx context.Context, actor *auth.Actor, in UploadDocumentInput) (*DocumentDTO, error) {
	clean, err := validateUploadInput(in, m.maxUploadBytes)
	if err != nil {
		return nil, err
	}
	docID := uuid.New()
	key := storage.BuildDocumentKey(actor.OrgID, docID, clean.fileType)
	if err := m.store.Upload(ctx, key, clean.contentType, bytes.NewReader(in.FileBytes), int64(len(in.FileBytes))); err != nil {
		return nil, err
	}
	doc := Document{
		ID:             docID,
		OrganizationID: actor.OrgID,
		DivisionID:     clean.divisionID,
		Title:          clean.title,
		Version:        clean.version,
		AccessLevel:    clean.accessLevel,
		Status:         clean.status,
		IndexingStatus: IndexingProcessing,
		FileName:       clean.fileName,
		FileType:       clean.fileType,
		StoragePath:    key,
		UpdatedAt:      time.Now(),
	}
	if m.docs[actor.OrgID] == nil {
		m.docs[actor.OrgID] = make(map[uuid.UUID]Document)
	}
	m.docs[actor.OrgID][docID] = doc
	dto := toDocumentDTO(doc)
	return &dto, nil
}

func (m *inMemoryDocService) UpdateDocument(_ context.Context, actor *auth.Actor, docID uuid.UUID, in UpdateDocumentInput) (*DocumentDTO, error) {
	orgDocs := m.docs[actor.OrgID]
	existing, ok := orgDocs[docID]
	if !ok {
		return nil, ErrDocumentNotFound
	}
	updates, effectiveDiv, err := buildDocumentUpdates(existing, in)
	if err != nil {
		return nil, err
	}
	if v, ok := updates["title"].(string); ok {
		existing.Title = v
	}
	if v, ok := updates["status"].(string); ok {
		existing.Status = v
	}
	if v, ok := updates["access_level"].(string); ok {
		existing.AccessLevel = v
	}
	existing.DivisionID = effectiveDiv
	orgDocs[docID] = existing
	dto := toDocumentDTO(existing)
	return &dto, nil
}

func (m *inMemoryDocService) DeleteDocument(ctx context.Context, orgID, docID uuid.UUID) error {
	orgDocs := m.docs[orgID]
	existing, ok := orgDocs[docID]
	if !ok {
		return ErrDocumentNotFound
	}
	delete(orgDocs, docID)
	return m.store.Delete(ctx, existing.StoragePath)
}

func TestDocumentUploadValidationS3LifecycleAndMultiTenant(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtMgr, _ := auth.NewJWTManager("super-secret-jwt-key-minimal-16-chars", time.Hour)

	orgA := uuid.New()
	orgB := uuid.New()
	adminA := uuid.New()
	staffA := uuid.New()
	adminB := uuid.New()

	loader := &fakeActorLoader{
		actors: map[uuid.UUID]*auth.Actor{
			adminA: {UserID: adminA, OrgID: orgA, Role: auth.RoleAdmin, IsActive: true},
			staffA: {UserID: staffA, OrgID: orgA, Role: auth.RoleStaff, IsActive: true},
			adminB: {UserID: adminB, OrgID: orgB, Role: auth.RoleAdmin, IsActive: true},
		},
	}

	s3Mock := newFakeS3Storage()
	svc := newInMemoryDocService(s3Mock, 20)
	h := NewHandler(svc, 20)

	r := gin.New()
	admin := r.Group("/api/v1")
	admin.Use(auth.RequireAuth(jwtMgr, loader), auth.RequireAdmin())
	admin.GET("/documents", h.ListDocuments)
	admin.POST("/documents", h.UploadDocument)
	admin.PATCH("/documents/:id", h.UpdateDocument)
	admin.DELETE("/documents/:id", h.DeleteDocument)

	tokenAdminA, _ := jwtMgr.GenerateToken(adminA, orgA, auth.RoleAdmin)
	tokenStaffA, _ := jwtMgr.GenerateToken(staffA, orgA, auth.RoleStaff)
	tokenAdminB, _ := jwtMgr.GenerateToken(adminB, orgB, auth.RoleAdmin)

	// 1. Staff ditolak 403
	req := httptest.NewRequest(http.MethodGet, "/api/v1/documents", nil)
	req.Header.Set("Authorization", "Bearer "+tokenStaffA)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for staff, got %d", rec.Code)
	}

	buildMultipart := func(fileName, content, title, version, accessLevel, divisionID, status string) (*bytes.Buffer, string) {
		var b bytes.Buffer
		w := multipart.NewWriter(&b)
		fw, _ := w.CreateFormFile("file", fileName)
		_, _ = fw.Write([]byte(content))
		_ = w.WriteField("title", title)
		_ = w.WriteField("version", version)
		_ = w.WriteField("access_level", accessLevel)
		if divisionID != "" {
			_ = w.WriteField("division_id", divisionID)
		}
		if status != "" {
			_ = w.WriteField("status", status)
		}
		_ = w.Close()
		return &b, w.FormDataContentType()
	}

	// 2. Ekstensi tidak didukung (.exe) -> 422
	badExtBody, badExtCT := buildMultipart("malware.exe", "bin", "SOP", "v1.0", AccessAllStaff, "", StatusPublished)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/documents", badExtBody)
	req.Header.Set("Content-Type", badExtCT)
	req.Header.Set("Authorization", "Bearer "+tokenAdminA)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for unsupported extension, got %d", rec.Code)
	}

	// 3. division_only tanpa division_id -> 422
	noDivBody, noDivCT := buildMultipart("sop.pdf", "%PDF-1.4...", "SOP CS", "v1.0", AccessDivisionOnly, "", StatusPublished)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/documents", noDivBody)
	req.Header.Set("Content-Type", noDivCT)
	req.Header.Set("Authorization", "Bearer "+tokenAdminA)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 when division_only lacks division_id, got %d", rec.Code)
	}

	// 3b. Spoofed file: ekstensi .pdf tetapi isinya bukan PDF (%PDF-) -> wajib ditolak 422
	spoofPDFBody, spoofPDFCT := buildMultipart("palsu.pdf", "<html><script>alert(1)</script></html>", "SOP Palsu", "v1.0", AccessAllStaff, "", StatusPublished)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/documents", spoofPDFBody)
	req.Header.Set("Content-Type", spoofPDFCT)
	req.Header.Set("Authorization", "Bearer "+tokenAdminA)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for spoofed PDF content without %%PDF- magic header, got %d", rec.Code)
	}

	// 4. Upload valid -> 201 Created, indexing_status = processing, tersimpan di S3 dengan prefix orgA & server-determined Content-Type
	okBody, okCT := buildMultipart("sop_refund.md", "# Refund\n50% untuk H-1", "SOP Refund", "v2.0", AccessAllStaff, "", StatusPublished)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/documents", okBody)
	req.Header.Set("Content-Type", okCT)
	req.Header.Set("Authorization", "Bearer "+tokenAdminA)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 uploading valid SOP, got %d (%s)", rec.Code, rec.Body.String())
	}

	var uploaded struct {
		Document DocumentDTO `json:"document"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &uploaded)
	if uploaded.Document.IndexingStatus != IndexingProcessing {
		t.Fatalf("expected processing status, got %s", uploaded.Document.IndexingStatus)
	}

	expectedS3Key := "orgs/" + orgA.String() + "/docs/" + uploaded.Document.ID.String() + ".md"
	if _, exists := s3Mock.objects[expectedS3Key]; !exists {
		t.Fatalf("expected S3 object at %q", expectedS3Key)
	}
	if s3Mock.contentTypes[expectedS3Key] != "text/markdown; charset=utf-8" {
		t.Fatalf("expected server-determined Content-Type 'text/markdown; charset=utf-8', got %q", s3Mock.contentTypes[expectedS3Key])
	}

	// 5. Admin B mencoba menghapus dokumen milik Org A -> 404 NOT_FOUND, objek S3 Org A tetap aman
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/documents/"+uploaded.Document.ID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+tokenAdminB)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when Admin B deletes Org A doc, got %d", rec.Code)
	}
	if _, exists := s3Mock.objects[expectedS3Key]; !exists {
		t.Fatal("S3 object should NOT have been deleted by cross-tenant request")
	}

	// 6. Admin A menghapus dokumen -> 200 OK & objek S3 ikut terhapus
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/documents/"+uploaded.Document.ID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+tokenAdminA)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"deleted":true`) {
		t.Fatalf("expected 200 deleted:true, got %d (%s)", rec.Code, rec.Body.String())
	}
	if _, exists := s3Mock.objects[expectedS3Key]; exists {
		t.Fatal("expected S3 object to be deleted after document deletion")
	}
}
