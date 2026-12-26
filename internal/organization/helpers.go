package organization

import (
	"errors"
	"strings"
	"time"

	"citero-api/internal/auth"
	"citero-api/internal/httpx"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type cleanCreateUser struct {
	name        string
	email       string
	password    string
	role        string
	divisionIDs []uuid.UUID
}

type cleanUpdateUser struct {
	updates      map[string]any
	hasDivisions bool
	divisionIDs  []uuid.UUID
}

func validateCreateUserInput(in CreateUserInput) (*cleanCreateUser, error) {
	name := strings.TrimSpace(in.Name)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	role := strings.TrimSpace(in.Role)
	password := in.Password

	fields := make(map[string]string)
	if name == "" || len(name) > 150 {
		fields["name"] = "Full name is required (maximum 150 characters)"
	}
	if !httpx.IsValidEmail(email) {
		fields["email"] = "Enter a valid email address"
	}
	if pwMsg := httpx.ValidatePasswordStrength(password); pwMsg != "" {
		fields["password"] = pwMsg
	}
	if !auth.IsValidRole(role) {
		fields["role"] = "Role must be 'admin' or 'staff'"
	}

	divIDs, err := httpx.ParseUniqueUUIDs(in.DivisionIDs)
	if err != nil {
		fields["division_ids"] = "division_ids must contain valid UUIDs"
	}
	if len(fields) > 0 {
		return nil, httpx.NewValidationFault(fields)
	}

	return &cleanCreateUser{
		name:        name,
		email:       email,
		password:    password,
		role:        role,
		divisionIDs: divIDs,
	}, nil
}

func validateUpdateUserInput(actor *auth.Actor, targetUserID uuid.UUID, in UpdateUserInput) (*cleanUpdateUser, error) {
	fields := make(map[string]string)
	updates := map[string]any{
		"updated_at": time.Now(),
	}

	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" || len(name) > 150 {
			fields["name"] = "Full name is required (maximum 150 characters)"
		} else {
			updates["name"] = name
		}
	}

	if in.Role != nil {
		role := strings.TrimSpace(*in.Role)
		if !auth.IsValidRole(role) {
			fields["role"] = "Role must be 'admin' or 'staff'"
		} else if targetUserID == actor.UserID && role != auth.RoleAdmin {
			fields["role"] = "You cannot demote your own Admin account"
		} else {
			updates["role"] = role
		}
	}

	if in.IsActive != nil {
		if !*in.IsActive && targetUserID == actor.UserID {
			fields["is_active"] = "You cannot deactivate your own account"
		} else {
			updates["is_active"] = *in.IsActive
		}
	}

	var divIDs []uuid.UUID
	hasDivisions := in.DivisionIDs != nil
	if hasDivisions {
		parsed, err := httpx.ParseUniqueUUIDs(*in.DivisionIDs)
		if err != nil {
			fields["division_ids"] = "division_ids must contain valid UUIDs"
		} else {
			divIDs = parsed
		}
	}

	if len(fields) > 0 {
		return nil, httpx.NewValidationFault(fields)
	}

	return &cleanUpdateUser{
		updates:      updates,
		hasDivisions: hasDivisions,
		divisionIDs:  divIDs,
	}, nil
}

func orderDivisionsByName(db *gorm.DB) *gorm.DB {
	return db.Order("divisions.name ASC")
}

func ensureUserExistsInOrg(tx *gorm.DB, orgID, userID uuid.UUID) error {
	var u auth.User
	err := tx.Select("id").Where("id = ? AND organization_id = ?", userID, orgID).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrUserNotFound
	}
	return err
}

func verifyOrgDivisions(tx *gorm.DB, orgID uuid.UUID, divIDs []uuid.UUID) error {
	if len(divIDs) == 0 {
		return nil
	}

	var count int64
	if err := tx.Model(&auth.Division{}).
		Where("organization_id = ? AND id IN ?", orgID, divIDs).
		Count(&count).Error; err != nil {
		return err
	}

	if int(count) != len(divIDs) {
		return httpx.SingleFieldFault("division_ids", "One or more selected divisions do not belong to your organization")
	}
	return nil
}

func replaceUserDivisions(tx *gorm.DB, userID uuid.UUID, divIDs []uuid.UUID, clearExisting bool) error {
	if clearExisting {
		if err := tx.Where("user_id = ?", userID).Delete(&auth.UserDivision{}).Error; err != nil {
			return err
		}
	}
	if len(divIDs) == 0 {
		return nil
	}

	links := make([]auth.UserDivision, 0, len(divIDs))
	for _, dID := range divIDs {
		links = append(links, auth.UserDivision{
			UserID:     userID,
			DivisionID: dID,
		})
	}
	return tx.Create(&links).Error
}

func loadUserWithDivisions(tx *gorm.DB, orgID, userID uuid.UUID) (auth.User, error) {
	var user auth.User
	err := tx.
		Preload("Divisions", orderDivisionsByName).
		Where("id = ? AND organization_id = ?", userID, orgID).
		First(&user).Error
	return user, err
}
