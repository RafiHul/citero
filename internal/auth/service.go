package auth

import (
	"context"
	"errors"
	"net/mail"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

var (
	ErrSlugTaken          = errors.New("slug organisasi sudah digunakan")
	ErrInvalidCredentials = errors.New("slug organisasi, email, atau password salah")
	ErrAccountInactive    = errors.New("akun Anda telah dinonaktifkan, silakan hubungi Admin organisasi")
	ErrNotFound           = errors.New("data tidak ditemukan")

	slugRegex = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
)

type ValidationFault struct {
	Fields map[string]string
}

func (v *ValidationFault) Error() string {
	return "validasi input gagal"
}

type RegisterOrgInput struct {
	OrganizationName string `json:"organization_name"`
	OrganizationSlug string `json:"organization_slug"`
	AdminName        string `json:"admin_name"`
	Email            string `json:"email"`
	Password         string `json:"password"`
}

type LoginInput struct {
	OrganizationSlug string `json:"organization_slug"`
	Email            string `json:"email"`
	Password         string `json:"password"`
}

type AuthResponse struct {
	Token        string          `json:"token"`
	Organization OrganizationDTO `json:"organization"`
	User         AuthUserDTO     `json:"user"`
}

type MeResponse struct {
	User         MeUserDTO         `json:"user"`
	Organization MeOrganizationDTO `json:"organization"`
}

type AuthService interface {
	ActorLoader
	RegisterOrg(ctx context.Context, in RegisterOrgInput) (*AuthResponse, error)
	Login(ctx context.Context, in LoginInput) (*AuthResponse, error)
	GetMe(ctx context.Context, actor *Actor) (*MeResponse, error)
}

type Service struct {
	db     *gorm.DB
	jwtMgr *JWTManager
}

func NewService(db *gorm.DB, jwtMgr *JWTManager) *Service {
	return &Service{
		db:     db,
		jwtMgr: jwtMgr,
	}
}

func (s *Service) RegisterOrg(ctx context.Context, in RegisterOrgInput) (*AuthResponse, error) {
	orgName := strings.TrimSpace(in.OrganizationName)
	orgSlug := strings.ToLower(strings.TrimSpace(in.OrganizationSlug))
	adminName := strings.TrimSpace(in.AdminName)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	password := in.Password

	fields := make(map[string]string)
	if orgName == "" || len(orgName) > 150 {
		fields["organization_name"] = "Nama organisasi wajib diisi (maksimal 150 karakter)"
	}
	if len(orgSlug) < 3 || len(orgSlug) > 100 || !slugRegex.MatchString(orgSlug) {
		fields["organization_slug"] = "Slug organisasi harus 3-100 karakter (huruf kecil, angka, dan tanda hubung)"
	}
	if adminName == "" || len(adminName) > 150 {
		fields["admin_name"] = "Nama admin wajib diisi (maksimal 150 karakter)"
	}
	if !isValidEmail(email) {
		fields["email"] = "Format email tidak valid"
	}
	if len(password) < 8 || len([]byte(password)) > 72 {
		fields["password"] = "Password wajib 8-72 karakter"
	}
	if len(fields) > 0 {
		return nil, &ValidationFault{Fields: fields}
	}

	passwordHash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	var org Organization
	var user User

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		org = Organization{
			ID:   uuid.New(),
			Name: orgName,
			Slug: orgSlug,
		}
		if err := tx.Create(&org).Error; err != nil {
			if isUniqueViolation(err) {
				return ErrSlugTaken
			}
			return err
		}

		user = User{
			ID:             uuid.New(),
			OrganizationID: org.ID,
			Name:           adminName,
			Email:          email,
			PasswordHash:   passwordHash,
			Role:           RoleAdmin,
			IsActive:       true,
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	token, err := s.jwtMgr.GenerateToken(user.ID, org.ID, user.Role)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		Token: token,
		Organization: OrganizationDTO{
			ID:   org.ID,
			Name: org.Name,
			Slug: org.Slug,
		},
		User: AuthUserDTO{
			ID:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			Role:      user.Role,
			Divisions: []DivisionDTO{},
		},
	}, nil
}

func (s *Service) Login(ctx context.Context, in LoginInput) (*AuthResponse, error) {
	orgSlug := strings.ToLower(strings.TrimSpace(in.OrganizationSlug))
	email := strings.ToLower(strings.TrimSpace(in.Email))
	password := in.Password

	fields := make(map[string]string)
	if orgSlug == "" {
		fields["organization_slug"] = "Slug organisasi wajib diisi"
	}
	if email == "" {
		fields["email"] = "Email wajib diisi"
	}
	if password == "" {
		fields["password"] = "Password wajib diisi"
	}
	if len(fields) > 0 {
		return nil, &ValidationFault{Fields: fields}
	}

	var org Organization
	if err := s.db.WithContext(ctx).Where("slug = ?", orgSlug).First(&org).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	var user User
	err := s.db.WithContext(ctx).
		Preload("Divisions", func(db *gorm.DB) *gorm.DB {
			return db.Order("divisions.name ASC")
		}).
		Where("organization_id = ? AND email = ?", org.ID, email).
		First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if !CheckPassword(password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, ErrAccountInactive
	}

	token, err := s.jwtMgr.GenerateToken(user.ID, org.ID, user.Role)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		Token: token,
		Organization: OrganizationDTO{
			ID:   org.ID,
			Name: org.Name,
			Slug: org.Slug,
		},
		User: AuthUserDTO{
			ID:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			Role:      user.Role,
			Divisions: ToDivisionDTOs(user.Divisions),
		},
	}, nil
}

func (s *Service) LoadActiveActor(ctx context.Context, userID, orgID uuid.UUID) (*Actor, error) {
	var user User
	err := s.db.WithContext(ctx).
		Preload("Divisions", func(db *gorm.DB) *gorm.DB {
			return db.Order("divisions.name ASC")
		}).
		Where("id = ? AND organization_id = ?", userID, orgID).
		First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	divDTOs := ToDivisionDTOs(user.Divisions)
	divIDs := make([]uuid.UUID, 0, len(user.Divisions))
	for _, d := range user.Divisions {
		divIDs = append(divIDs, d.ID)
	}

	return &Actor{
		UserID:      user.ID,
		OrgID:       user.OrganizationID,
		Name:        user.Name,
		Email:       user.Email,
		Role:        user.Role,
		IsActive:    user.IsActive,
		Divisions:   divDTOs,
		DivisionIDs: divIDs,
	}, nil
}

func (s *Service) GetMe(ctx context.Context, actor *Actor) (*MeResponse, error) {
	var org Organization
	if err := s.db.WithContext(ctx).Where("id = ?", actor.OrgID).First(&org).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var llmConfigured bool
	err := s.db.WithContext(ctx).
		Raw("SELECT EXISTS(SELECT 1 FROM organization_llm_settings WHERE organization_id = ?)", actor.OrgID).
		Scan(&llmConfigured).Error
	if err != nil {
		return nil, err
	}

	return &MeResponse{
		User: MeUserDTO{
			ID:        actor.UserID,
			Name:      actor.Name,
			Email:     actor.Email,
			Role:      actor.Role,
			IsActive:  actor.IsActive,
			Divisions: actor.Divisions,
		},
		Organization: MeOrganizationDTO{
			ID:            org.ID,
			Name:          org.Name,
			Slug:          org.Slug,
			LLMConfigured: llmConfigured,
		},
	}, nil
}

func isValidEmail(email string) bool {
	if email == "" || len(email) > 255 {
		return false
	}
	parsed, err := mail.ParseAddress(email)
	return err == nil && parsed.Address == email && strings.Contains(email, "@")
}

func isUniqueViolation(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return true
	}
	return false
}
