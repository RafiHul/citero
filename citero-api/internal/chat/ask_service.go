package chat

import (
	"context"
	"time"

	"citero-api/internal/aiclient"
	"citero-api/internal/auth"
)

func (s *Service) Ask(ctx context.Context, actor *auth.Actor, in AskRequest) (*AskResponse, error) {
	question, requestedSessionID, err := validateAskRequest(in)
	if err != nil {
		return nil, err
	}

	start := time.Now()

	llmCfg, err := s.llmSettings.GetDecryptedLLMConfig(ctx, actor.OrgID)
	if err != nil {
		return nil, err
	}

	session, err := s.resolveOrCreateSession(ctx, actor, requestedSessionID, question)
	if err != nil {
		return nil, err
	}

	queryVec, err := s.ai.Embed(ctx, question)
	if err != nil {
		return nil, err
	}

	retrieved, err := s.chunks.SearchAuthorizedChunks(ctx, actor, queryVec, s.similarityThreshold, DefaultTopK)
	if err != nil {
		return nil, err
	}

	finalAnswer := SafeFallbackMessage
	finalCitations := []CitationDTO{}
	isGrounded := false

	if len(retrieved) > 0 {
		aiOut, askErr := s.ai.Ask(ctx, aiclient.AskInput{
			LLMConfig: aiclient.LLMConfig{
				BaseURL:     llmCfg.BaseURL,
				APIKey:      llmCfg.APIKey,
				ModelName:   llmCfg.ModelName,
				Temperature: llmCfg.Temperature,
				MaxTokens:   llmCfg.MaxTokens,
			},
			Question: question,
			Chunks:   toContextChunks(retrieved),
		})
		if askErr != nil {
			return nil, askErr
		}

		finalAnswer, finalCitations, isGrounded = verifyAndEnrichAnswer(aiOut, retrieved)
	}

	latencyMs := int(time.Since(start).Milliseconds())
	assistantMsg, err := s.persistChatTurnAndAudit(
		ctx,
		actor,
		session.ID,
		question,
		finalAnswer,
		finalCitations,
		isGrounded,
		latencyMs,
	)
	if err != nil {
		return nil, err
	}

	return &AskResponse{
		SessionID: session.ID,
		Message:   assistantMsg,
	}, nil
}
