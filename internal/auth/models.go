package auth

import (
	"time"

	"github.com/google/uuid"
)

type Organization struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name      string    `gorm:"column:name;not null"`
	Slug      string    `gorm:"column:slug;not null;uniqueIndex"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (Organization) TableName() string {
	return "organizations"
}

type Division struct {
	ID             uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	OrganizationID uuid.UUID `gorm:"type:uuid;column:organization_id;not null"`
	Name           string    `gorm:"column:name;not null"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (Division) TableName() string {
	return "divisions"
}

type User struct {
	ID             uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	OrganizationID uuid.UUID  `gorm:"type:uuid;column:organization_id;not null"`
	Name           string     `gorm:"column:name;not null"`
	Email          string     `gorm:"column:email;not null"`
	PasswordHash   string     `gorm:"column:password_hash;not null"`
	Role           string     `gorm:"column:role;not null"`
	IsActive       bool       `gorm:"column:is_active;not null;default:true"`
	Divisions      []Division `gorm:"many2many:user_divisions;joinForeignKey:UserID;joinReferences:DivisionID"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
}

func (User) TableName() string {
	return "users"
}

type UserDivision struct {
	UserID     uuid.UUID `gorm:"type:uuid;column:user_id;primaryKey"`
	DivisionID uuid.UUID `gorm:"type:uuid;column:division_id;primaryKey"`
}

func (UserDivision) TableName() string {
	return "user_divisions"
}

// orgLLMSettingRef dipakai oleh GetMe melalui GORM Model untuk mengecek keberadaan pengaturan LLM organisasi.
type orgLLMSettingRef struct {
	OrganizationID uuid.UUID `gorm:"type:uuid;column:organization_id;primaryKey"`
}

func (orgLLMSettingRef) TableName() string {
	return "organization_llm_settings"
}

// DTOs sesuai api_contract.md

type DivisionDTO struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type OrganizationDTO struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
}

type MeOrganizationDTO struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
	LLMConfigured bool      `json:"llm_configured"`
}

type AuthUserDTO struct {
	ID        uuid.UUID     `json:"id"`
	Name      string        `json:"name"`
	Email     string        `json:"email"`
	Role      string        `json:"role"`
	Divisions []DivisionDTO `json:"divisions"`
}

type MeUserDTO struct {
	ID        uuid.UUID     `json:"id"`
	Name      string        `json:"name"`
	Email     string        `json:"email"`
	Role      string        `json:"role"`
	IsActive  bool          `json:"is_active"`
	Divisions []DivisionDTO `json:"divisions"`
}

func ToDivisionDTOs(divs []Division) []DivisionDTO {
	out := make([]DivisionDTO, 0, len(divs))
	for _, d := range divs {
		out = append(out, DivisionDTO{
			ID:   d.ID,
			Name: d.Name,
		})
	}
	return out
}
