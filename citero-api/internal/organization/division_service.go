package organization

import (
	"context"
	"strings"

	"citero-api/internal/auth"
	"citero-api/internal/database"
	"citero-api/internal/httpx"

	"github.com/google/uuid"
)

func (s *Service) ListDivisions(ctx context.Context, orgID uuid.UUID) ([]DivisionItemDTO, error) {
	var divs []auth.Division
	err := s.db.WithContext(ctx).
		Where("organization_id = ?", orgID).
		Order("name ASC").
		Find(&divs).Error
	if err != nil {
		return nil, err
	}

	out := make([]DivisionItemDTO, 0, len(divs))
	for _, d := range divs {
		out = append(out, DivisionItemDTO{
			ID:        d.ID,
			Name:      d.Name,
			CreatedAt: d.CreatedAt,
		})
	}
	return out, nil
}

func (s *Service) CreateDivision(ctx context.Context, orgID uuid.UUID, in CreateDivisionInput) (*DivisionItemDTO, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, httpx.SingleFieldFault("name", "Division name is required (maximum 100 characters)")
	}

	div := auth.Division{
		ID:             uuid.New(),
		OrganizationID: orgID,
		Name:           name,
	}

	if err := s.db.WithContext(ctx).Create(&div).Error; err != nil {
		if database.IsUniqueViolation(err) {
			return nil, ErrDivisionExists
		}
		return nil, err
	}

	return &DivisionItemDTO{
		ID:        div.ID,
		Name:      div.Name,
		CreatedAt: div.CreatedAt,
	}, nil
}
