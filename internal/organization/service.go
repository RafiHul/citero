package organization

import (
	"context"
	"errors"

	"citero-api/internal/auth"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrDivisionExists = errors.New("a division with this name already exists in this organization")
	ErrEmailExists    = errors.New("this email address is already registered in this organization")
	ErrUserNotFound   = errors.New("user not found")
)

type OrganizationService interface {
	ListDivisions(ctx context.Context, orgID uuid.UUID) ([]DivisionItemDTO, error)
	CreateDivision(ctx context.Context, orgID uuid.UUID, in CreateDivisionInput) (*DivisionItemDTO, error)
	ListUsers(ctx context.Context, orgID uuid.UUID, page, limit int) (*ListUsersResponse, error)
	CreateUser(ctx context.Context, orgID uuid.UUID, in CreateUserInput) (*UserItemDTO, error)
	UpdateUser(ctx context.Context, actor *auth.Actor, targetUserID uuid.UUID, in UpdateUserInput) (*UserItemDTO, error)
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}
