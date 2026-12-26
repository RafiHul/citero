package organization

import (
	"time"

	"citero-api/internal/auth"

	"github.com/google/uuid"
)

type DivisionItemDTO struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateDivisionInput struct {
	Name string `json:"name"`
}

type UserItemDTO struct {
	ID        uuid.UUID          `json:"id"`
	Name      string             `json:"name"`
	Email     string             `json:"email"`
	Role      string             `json:"role"`
	IsActive  bool               `json:"is_active"`
	Divisions []auth.DivisionDTO `json:"divisions"`
	CreatedAt time.Time          `json:"created_at"`
}

type PaginationMeta struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

type ListUsersResponse struct {
	Users []UserItemDTO  `json:"users"`
	Meta  PaginationMeta `json:"meta"`
}

type CreateUserInput struct {
	Name        string   `json:"name"`
	Email       string   `json:"email"`
	Password    string   `json:"password"`
	Role        string   `json:"role"`
	DivisionIDs []string `json:"division_ids"`
}

type UpdateUserInput struct {
	Name        *string   `json:"name"`
	Role        *string   `json:"role"`
	IsActive    *bool     `json:"is_active"`
	DivisionIDs *[]string `json:"division_ids"`
}

func toUserItemDTO(u auth.User) UserItemDTO {
	return UserItemDTO{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		Role:      u.Role,
		IsActive:  u.IsActive,
		Divisions: auth.ToDivisionDTOs(u.Divisions),
		CreatedAt: u.CreatedAt,
	}
}
