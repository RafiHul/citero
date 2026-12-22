package chat

import (
	"context"
	"errors"

	"citero-api/internal/auth"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (s *Service) ListSessions(ctx context.Context, actor *auth.Actor) ([]SessionSummaryDTO, error) {
	var rows []ChatSession
	err := s.db.WithContext(ctx).
		Where("organization_id = ? AND user_id = ?", actor.OrgID, actor.UserID).
		Order("updated_at DESC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	out := make([]SessionSummaryDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, SessionSummaryDTO{
			ID:        r.ID,
			Title:     derefTitle(r.Title),
			UpdatedAt: r.UpdatedAt,
		})
	}
	return out, nil
}

func (s *Service) GetSessionMessages(ctx context.Context, actor *auth.Actor, sessionID uuid.UUID) (*SessionMessagesResponse, error) {
	var session ChatSession
	err := s.db.WithContext(ctx).
		Where("id = ? AND organization_id = ? AND user_id = ?", sessionID, actor.OrgID, actor.UserID).
		First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}

	var rows []ChatMessage
	err = s.db.WithContext(ctx).
		Where("session_id = ?", session.ID).
		Order("created_at ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	messages := make([]MessageDTO, 0, len(rows))
	for _, r := range rows {
		dto, convErr := toMessageDTO(r)
		if convErr != nil {
			return nil, convErr
		}
		messages = append(messages, dto)
	}

	return &SessionMessagesResponse{
		Session: SessionHeaderDTO{
			ID:    session.ID,
			Title: derefTitle(session.Title),
		},
		Messages: messages,
	}, nil
}

func (s *Service) GetChunkDetail(ctx context.Context, actor *auth.Actor, chunkID uuid.UUID) (*ChunkDetailDTO, error) {
	return s.chunks.GetAuthorizedChunkByID(ctx, actor, chunkID)
}
