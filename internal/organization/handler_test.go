package organization

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"citero-api/internal/auth"
	"citero-api/internal/httpx"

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

type fakeOrgService struct {
	divisions map[uuid.UUID][]DivisionItemDTO
	users     map[uuid.UUID]map[uuid.UUID]UserItemDTO
}

func newFakeOrgService() *fakeOrgService {
	return &fakeOrgService{
		divisions: make(map[uuid.UUID][]DivisionItemDTO),
		users:     make(map[uuid.UUID]map[uuid.UUID]UserItemDTO),
	}
}

func (f *fakeOrgService) ListDivisions(_ context.Context, orgID uuid.UUID) ([]DivisionItemDTO, error) {
	divs := f.divisions[orgID]
	if divs == nil {
		return []DivisionItemDTO{}, nil
	}
	return divs, nil
}

func (f *fakeOrgService) CreateDivision(_ context.Context, orgID uuid.UUID, in CreateDivisionInput) (*DivisionItemDTO, error) {
	if in.Name == "" {
		return nil, httpx.SingleFieldFault("name", "wajib diisi")
	}
	for _, d := range f.divisions[orgID] {
		if d.Name == in.Name {
			return nil, ErrDivisionExists
		}
	}
	item := DivisionItemDTO{ID: uuid.New(), Name: in.Name, CreatedAt: time.Now()}
	f.divisions[orgID] = append(f.divisions[orgID], item)
	return &item, nil
}

func (f *fakeOrgService) ListUsers(_ context.Context, orgID uuid.UUID, page, limit int) (*ListUsersResponse, error) {
	orgUsers := f.users[orgID]
	items := make([]UserItemDTO, 0, len(orgUsers))
	for _, u := range orgUsers {
		items = append(items, u)
	}
	return &ListUsersResponse{
		Users: items,
		Meta:  PaginationMeta{Page: page, Limit: limit, Total: int64(len(items))},
	}, nil
}

func (f *fakeOrgService) CreateUser(_ context.Context, orgID uuid.UUID, in CreateUserInput) (*UserItemDTO, error) {
	divIDs, err := httpx.ParseUniqueUUIDs(in.DivisionIDs)
	if err != nil {
		return nil, httpx.SingleFieldFault("division_ids", "invalid uuid")
	}

	// Pastikan setiap division_id milik orgID yang sama
	validDivs := make(map[uuid.UUID]string)
	for _, d := range f.divisions[orgID] {
		validDivs[d.ID] = d.Name
	}
	userDivs := make([]auth.DivisionDTO, 0, len(divIDs))
	for _, id := range divIDs {
		name, ok := validDivs[id]
		if !ok {
			return nil, httpx.SingleFieldFault("division_ids", "divisi lintas organisasi ditolak")
		}
		userDivs = append(userDivs, auth.DivisionDTO{ID: id, Name: name})
	}

	if f.users[orgID] == nil {
		f.users[orgID] = make(map[uuid.UUID]UserItemDTO)
	}
	u := UserItemDTO{
		ID:        uuid.New(),
		Name:      in.Name,
		Email:     in.Email,
		Role:      in.Role,
		IsActive:  true,
		Divisions: userDivs,
		CreatedAt: time.Now(),
	}
	f.users[orgID][u.ID] = u
	return &u, nil
}

func (f *fakeOrgService) UpdateUser(_ context.Context, actor *auth.Actor, targetUserID uuid.UUID, in UpdateUserInput) (*UserItemDTO, error) {
	if in.IsActive != nil && !*in.IsActive && targetUserID == actor.UserID {
		return nil, httpx.SingleFieldFault("is_active", "self deactivation forbidden")
	}
	orgUsers := f.users[actor.OrgID]
	u, ok := orgUsers[targetUserID]
	if !ok {
		return nil, ErrUserNotFound
	}
	if in.Name != nil {
		u.Name = *in.Name
	}
	if in.IsActive != nil {
		u.IsActive = *in.IsActive
	}
	orgUsers[targetUserID] = u
	return &u, nil
}

func TestMultiTenantAndRBACOrganizationEndpoints(t *testing.T) {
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

	svc := newFakeOrgService()
	h := NewHandler(svc)

	r := gin.New()
	admin := r.Group("/api/v1")
	admin.Use(auth.RequireAuth(jwtMgr, loader), auth.RequireAdmin())
	admin.GET("/divisions", h.ListDivisions)
	admin.POST("/divisions", h.CreateDivision)
	admin.GET("/users", h.ListUsers)
	admin.POST("/users", h.CreateUser)
	admin.PATCH("/users/:id", h.UpdateUser)

	tokenAdminA, _ := jwtMgr.GenerateToken(adminA, orgA, auth.RoleAdmin)
	tokenStaffA, _ := jwtMgr.GenerateToken(staffA, orgA, auth.RoleStaff)
	tokenAdminB, _ := jwtMgr.GenerateToken(adminB, orgB, auth.RoleAdmin)

	// 1. Staff A ditolak 403 di endpoint Admin
	req := httptest.NewRequest(http.MethodGet, "/api/v1/divisions", nil)
	req.Header.Set("Authorization", "Bearer "+tokenStaffA)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for staff, got %d", rec.Code)
	}

	// 2. Admin A membuat 2 divisi ("CS" dan "Operasional")
	createDiv := func(token, name string) (int, DivisionItemDTO) {
		b, _ := json.Marshal(CreateDivisionInput{Name: name})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/divisions", bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		var out struct {
			Division DivisionItemDTO `json:"division"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out.Division
	}

	code, divCS := createDiv(tokenAdminA, "CS")
	if code != http.StatusCreated {
		t.Fatalf("expected 201 creating CS, got %d", code)
	}
	code, divOps := createDiv(tokenAdminA, "Operasional")
	if code != http.StatusCreated {
		t.Fatalf("expected 201 creating Operasional, got %d", code)
	}
	// Duplikat di Org A -> 409
	code, _ = createDiv(tokenAdminA, "CS")
	if code != http.StatusConflict {
		t.Fatalf("expected 409 duplicate division in same org, got %d", code)
	}
	// Nama sama di Org B -> 201 (isolasi multi-tenant)
	code, divOrgB := createDiv(tokenAdminB, "CS")
	if code != http.StatusCreated {
		t.Fatalf("expected 201 same division name in Org B, got %d", code)
	}

	// 3. Admin A membuat staf multi-divisi (CS + Operasional) -> 201
	userBody, _ := json.Marshal(CreateUserInput{
		Name:        "Siti",
		Email:       "siti@orga.id",
		Password:    "TempPass123!",
		Role:        auth.RoleStaff,
		DivisionIDs: []string{divCS.ID.String(), divOps.ID.String()},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(userBody))
	req.Header.Set("Authorization", "Bearer "+tokenAdminA)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating multi-division user, got %d (%s)", rec.Code, rec.Body.String())
	}
	var created struct {
		User UserItemDTO `json:"user"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if len(created.User.Divisions) != 2 {
		t.Fatalf("expected 2 divisions attached, got %d", len(created.User.Divisions))
	}

	// 4. Admin A mencoba memasang division milik Org B -> 422 VALIDATION_ERROR
	crossDivBody, _ := json.Marshal(CreateUserInput{
		Name:        "Bocor",
		Email:       "bocor@orga.id",
		Password:    "TempPass123!",
		Role:        auth.RoleStaff,
		DivisionIDs: []string{divOrgB.ID.String()},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(crossDivBody))
	req.Header.Set("Authorization", "Bearer "+tokenAdminA)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 assigning cross-org division, got %d", rec.Code)
	}

	// 5. Admin B mencoba PATCH user milik Org A -> 404 NOT_FOUND (zero cross-tenant leakage)
	newName := "Hacked"
	patchBody, _ := json.Marshal(UpdateUserInput{Name: &newName})
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+created.User.ID.String(), bytes.NewReader(patchBody))
	req.Header.Set("Authorization", "Bearer "+tokenAdminB)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when Admin B updates Org A user, got %d", rec.Code)
	}

	// 6. Admin A mencoba menonaktifkan dirinya sendiri -> 422
	falseVal := false
	selfDeactivate, _ := json.Marshal(UpdateUserInput{IsActive: &falseVal})
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+adminA.String(), bytes.NewReader(selfDeactivate))
	req.Header.Set("Authorization", "Bearer "+tokenAdminA)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 on self-deactivation, got %d", rec.Code)
	}
}
