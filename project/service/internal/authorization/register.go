package authorization

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/google/uuid"

	authorizationpg "github.com/Johncode248/Movie-Personalizer/project/common/authorization"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/credentials"
)

func (s *Service) Register(ctx context.Context, email, password, name string) (authorizationpg.SessionResponse, error) {
	tx := authorizationpg.NewRegisterTransaction()
	if err := s.initiateRegister(tx, email, password, name); err != nil {
		return authorizationpg.SessionResponse{}, err
	}
	if err := s.finalizeRegister(ctx, tx); err != nil {
		return authorizationpg.SessionResponse{}, err
	}
	s.log.Info("user registered", slog.String("account_id", tx.Account.Id.String()))
	return *tx.Session.Response, nil
}

func (s *Service) initiateRegister(tx *authorizationpg.RegisterTransaction, email, password, name string) error {
	hash, err := credentials.HashPassword(password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	tx.Account.Id = uuid.New()
	tx.Account.Email = strings.ToLower(strings.TrimSpace(email))
	tx.Account.Name = strings.TrimSpace(name)
	tx.Identity.AccountId = tx.Account.Id
	tx.Identity.PasswordHash = hash
	return s.initiateSession(tx.Session)
}

func (s *Service) finalizeRegister(ctx context.Context, tx *authorizationpg.RegisterTransaction) error {
	if err := s.accounts.Create(ctx, tx.Account); err != nil {
		return err
	}
	if err := s.identities.Create(ctx, tx.Identity); err != nil {
		s.rollbackRegister(ctx, tx)
		return err
	}
	if err := s.finalizeSession(ctx, tx.Session); err != nil {
		s.rollbackRegister(ctx, tx)
		return err
	}
	return nil
}

func (s *Service) rollbackRegister(ctx context.Context, tx *authorizationpg.RegisterTransaction) {
	if err := s.accounts.Delete(ctx, tx.Account.Id); err != nil {
		s.log.Error("register rollback failed", slog.String("account_id", tx.Account.Id.String()), slog.Any("error", err))
	}
}
