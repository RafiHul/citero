package organization

import (
	"context"
	"errors"

	"citero-api/internal/auth"
	"citero-api/internal/database"
	"citero-api/internal/httpx"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (s *Service) ListUsers(ctx context.Context, orgID uuid.UUID, page, limit int) (*ListUsersResponse, error) {
	cleanPage, cleanLimit, offset := httpx.NormalizePagination(page, limit)

	var total int64
	if err := s.db.WithContext(ctx).Model(&auth.User{}).Where("organization_id = ?", orgID).Count(&total).Error; err != nil {
		return nil, err
	}

	var users []auth.User
	err := s.db.WithContext(ctx).
		Preload("Divisions", orderDivisionsByName).
		Where("organization_id = ?", orgID).
		Order("created_at ASC").
		Limit(cleanLimit).
		Offset(offset).
		Find(&users).Error
	if err != nil {
		return nil, err
	}

	items := make([]UserItemDTO, 0, len(users))
	for _, u := range users {
		items = append(items, toUserItemDTO(u))
	}

	return &ListUsersResponse{
		Users: items,
		Meta: PaginationMeta{
			Page:  cleanPage,
			Limit: cleanLimit,
			Total: total,
		},
	}, nil
}

func (s *Service) CreateUser(ctx context.Context, orgID uuid.UUID, in CreateUserInput) (*UserItemDTO, error) {
	clean, err := validateCreateUserInput(in)
	if err != nil {
		return nil, err
	}

	passwordHash, err := auth.HashPassword(clean.password)
	if err != nil {
		return nil, err
	}

	var createdUser auth.User
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := verifyOrgDivisions(tx, orgID, clean.divisionIDs); err != nil {
			return err
		}

		createdUser = auth.User{
			ID:             uuid.New(),
			OrganizationID: orgID,
			Name:           clean.name,
			Email:          clean.email,
			PasswordHash:   passwordHash,
			Role:           clean.role,
			IsActive:       true,
		}
		if err := tx.Create(&createdUser).Error; err != nil {
			if database.IsUniqueViolation(err) {
				return ErrEmailExists
			}
			return err
		}

		if err := replaceUserDivisions(tx, createdUser.ID, clean.divisionIDs, false); err != nil {
			return err
		}

		createdUser, err = loadUserWithDivisions(tx, orgID, createdUser.ID)
		return err
	})
	if err != nil {
		return nil, err
	}

	dto := toUserItemDTO(createdUser)
	return &dto, nil
}

func (s *Service) UpdateUser(ctx context.Context, actor *auth.Actor, targetUserID uuid.UUID, in UpdateUserInput) (*UserItemDTO, error) {
	clean, err := validateUpdateUserInput(actor, targetUserID, in)
	if err != nil {
		return nil, err
	}

	var updatedUser auth.User
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := ensureUserExistsInOrg(tx, actor.OrgID, targetUserID); err != nil {
			return err
		}

		if clean.hasDivisions {
			if err := verifyOrgDivisions(tx, actor.OrgID, clean.divisionIDs); err != nil {
				return err
			}
		}

		if err := tx.Model(&auth.User{}).
			Where("id = ? AND organization_id = ?", targetUserID, actor.OrgID).
			Updates(clean.updates).Error; err != nil {
			return err
		}

		if clean.hasDivisions {
			if err := replaceUserDivisions(tx, targetUserID, clean.divisionIDs, true); err != nil {
				return err
			}
		}

		var loadErr error
		updatedUser, loadErr = loadUserWithDivisions(tx, actor.OrgID, targetUserID)
		return loadErr
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	dto := toUserItemDTO(updatedUser)
	return &dto, nil
}
