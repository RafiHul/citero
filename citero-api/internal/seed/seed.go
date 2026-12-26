package seed

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"citero-api/internal/auth"
	"citero-api/internal/httpx"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var slugRegex = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type Options struct {
	OrgName       string
	OrgSlug       string
	AdminName     string
	AdminEmail    string
	AdminPassword string
}

type Result struct {
	OrganizationID   uuid.UUID
	OrganizationName string
	OrganizationSlug string
	OrgCreated       bool

	AdminUserID uuid.UUID
	AdminName   string
	AdminEmail  string
	AdminRole   string
	UserCreated bool
}

func OptionsFromEnv() Options {
	return Options{
		OrgName:       getEnv("SEED_ORG_NAME", "Citero Demo Organization"),
		OrgSlug:       getEnv("SEED_ORG_SLUG", "citero-demo"),
		AdminName:     getEnv("SEED_ADMIN_NAME", "Super Admin"),
		AdminEmail:    getEnv("SEED_ADMIN_EMAIL", "admin@citero.local"),
		AdminPassword: getEnv("SEED_ADMIN_PASSWORD", "CiteroAdmin123!"),
	}
}

func ValidateOptions(opts Options) (Options, error) {
	clean := Options{
		OrgName:       strings.TrimSpace(opts.OrgName),
		OrgSlug:       strings.ToLower(strings.TrimSpace(opts.OrgSlug)),
		AdminName:     strings.TrimSpace(opts.AdminName),
		AdminEmail:    strings.ToLower(strings.TrimSpace(opts.AdminEmail)),
		AdminPassword: opts.AdminPassword,
	}

	if clean.OrgName == "" || len(clean.OrgName) > 150 {
		return Options{}, errors.New("SEED_ORG_NAME is required (maximum 150 characters)")
	}
	if len(clean.OrgSlug) < 3 || len(clean.OrgSlug) > 100 || !slugRegex.MatchString(clean.OrgSlug) {
		return Options{}, errors.New("SEED_ORG_SLUG must be 3-100 characters (lowercase letters, numbers, and single hyphens)")
	}
	if clean.AdminName == "" || len(clean.AdminName) > 150 {
		return Options{}, errors.New("SEED_ADMIN_NAME is required (maximum 150 characters)")
	}
	if !httpx.IsValidEmail(clean.AdminEmail) {
		return Options{}, errors.New("SEED_ADMIN_EMAIL must be a valid email address")
	}
	if pwMsg := httpx.ValidatePasswordStrength(clean.AdminPassword); pwMsg != "" {
		return Options{}, fmt.Errorf("SEED_ADMIN_PASSWORD invalid: %s", pwMsg)
	}

	return clean, nil
}

func Run(ctx context.Context, db *gorm.DB, opts Options) (*Result, error) {
	clean, err := ValidateOptions(opts)
	if err != nil {
		return nil, err
	}

	passwordHash, err := auth.HashPassword(clean.AdminPassword)
	if err != nil {
		return nil, err
	}

	var res Result
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var org auth.Organization
		orgErr := tx.Where("slug = ?", clean.OrgSlug).First(&org).Error
		if orgErr != nil {
			if !errors.Is(orgErr, gorm.ErrRecordNotFound) {
				return orgErr
			}
			org = auth.Organization{
				ID:   uuid.New(),
				Name: clean.OrgName,
				Slug: clean.OrgSlug,
			}
			if err := tx.Create(&org).Error; err != nil {
				return err
			}
			res.OrgCreated = true
		}

		res.OrganizationID = org.ID
		res.OrganizationName = org.Name
		res.OrganizationSlug = org.Slug

		var user auth.User
		userErr := tx.Where("organization_id = ? AND email = ?", org.ID, clean.AdminEmail).First(&user).Error
		if userErr != nil {
			if !errors.Is(userErr, gorm.ErrRecordNotFound) {
				return userErr
			}
			user = auth.User{
				ID:             uuid.New(),
				OrganizationID: org.ID,
				Name:           clean.AdminName,
				Email:          clean.AdminEmail,
				PasswordHash:   passwordHash,
				Role:           auth.RoleAdmin,
				IsActive:       true,
			}
			if err := tx.Create(&user).Error; err != nil {
				return err
			}
			res.UserCreated = true
		}

		res.AdminUserID = user.ID
		res.AdminName = user.Name
		res.AdminEmail = user.Email
		res.AdminRole = user.Role
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &res, nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
