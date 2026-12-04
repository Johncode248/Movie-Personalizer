package authorization

import (
	"context"
	stderrors "errors"
	"log/slog"
	"strings"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
	authorizationpg "github.com/Johncode248/Movie-Personalizer/project/common/authorization"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/credentials"
)

func (s *Service) Login(ctx context.Context, email, password string) (authorizationpg.SessionResponse, error) {
	tx := authorizationpg.NewLoginTransaction()
	if err := s.initiateLogin(ctx, tx, email, password); err != nil {
		return authorizationpg.SessionResponse{}, err
	}
	if err := s.finalizeLogin(ctx, tx); err != nil {
		return authorizationpg.SessionResponse{}, err
	}
	s.log.Info("user logged in", slog.String("account_id", tx.Account.Id.String()))
	return *tx.Session.Response, nil
}

func (s *Service) initiateLogin(ctx context.Context, tx *authorizationpg.LoginTransaction, email, password string) error {
	account, err := s.accounts.GetByEmail(ctx, strings.TrimSpace(email))
	if stderrors.Is(err, errors.NotFound) {
		credentials.CheckPassword(s.dummyHash, password)
		return errors.InvalidCredentials
	}
	if err != nil {
		return err
	}
	*tx.Account = account

	identity, err := s.identities.Get(ctx, account.Id)
	if err != nil {
		return err
	}
	*tx.Identity = identity

	if !credentials.CheckPassword(identity.PasswordHash, password) {
		s.log.Warn("login rejected", slog.String("account_id", account.Id.String()))
		return errors.InvalidCredentials
	}
	return s.initiateSession(tx.Session)
}

func (s *Service) finalizeLogin(ctx context.Context, tx *authorizationpg.LoginTransaction) error {
	return s.finalizeSession(ctx, tx.Session)
}
