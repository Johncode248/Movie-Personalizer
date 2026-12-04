package authorization

import (
	"context"
	stderrors "errors"
	"log/slog"
	"time"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
	authorizationpg "github.com/Johncode248/Movie-Personalizer/project/common/authorization"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/credentials"
)

func (s *Service) Refresh(ctx context.Context, refreshToken string) (authorizationpg.SessionResponse, error) {
	tx := authorizationpg.NewRefreshTransaction()
	if err := s.initiateRefresh(ctx, tx, refreshToken); err != nil {
		return authorizationpg.SessionResponse{}, err
	}
	if err := s.finalizeRefresh(ctx, tx); err != nil {
		return authorizationpg.SessionResponse{}, err
	}
	return *tx.Session.Response, nil
}

func (s *Service) initiateRefresh(ctx context.Context, tx *authorizationpg.RefreshTransaction, refreshToken string) error {
	consumed, err := s.tokens.Consume(ctx, credentials.HashRefreshToken(refreshToken))
	switch {
	case stderrors.Is(err, errors.NotFound):
		return errors.Unauthorized
	case stderrors.Is(err, errors.TokenReused):
		s.log.Warn("refresh token reuse detected, revoking all sessions", slog.String("account_id", consumed.AccountId.String()))
		if revokeErr := s.tokens.RevokeAll(ctx, consumed.AccountId); revokeErr != nil {
			return revokeErr
		}
		return errors.Unauthorized
	case err != nil:
		return err
	}
	*tx.Consumed = consumed
	if time.Now().After(consumed.ExpiresAt) {
		return errors.Unauthorized
	}

	account, err := s.accounts.GetById(ctx, consumed.AccountId)
	if stderrors.Is(err, errors.NotFound) {
		return errors.Unauthorized
	}
	if err != nil {
		return err
	}
	*tx.Account = account
	return s.initiateSession(tx.Session)
}

func (s *Service) finalizeRefresh(ctx context.Context, tx *authorizationpg.RefreshTransaction) error {
	return s.finalizeSession(ctx, tx.Session)
}
