package accounts

import (
	"context"
	stderrors "errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
	accountspg "github.com/Johncode248/Movie-Personalizer/project/common/accounts"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/credentials"
)

func (s *Service) Delete(ctx context.Context, accountId uuid.UUID, password string) error {
	tx := accountspg.NewDeleteTransaction()
	if err := s.initiateDelete(ctx, tx, accountId, password); err != nil {
		return err
	}
	if err := s.finalizeDelete(ctx, tx); err != nil {
		return err
	}
	s.log.Info("account deleted", slog.String("account_id", accountId.String()))
	return nil
}

func (s *Service) initiateDelete(ctx context.Context, tx *accountspg.DeleteTransaction, accountId uuid.UUID, password string) error {
	account, err := s.repo.GetById(ctx, accountId)
	if err != nil {
		return err
	}
	*tx.Account = account

	identity, err := s.identities.Get(ctx, accountId)
	if err != nil {
		return err
	}
	*tx.Identity = identity

	if !credentials.CheckPassword(identity.PasswordHash, password) {
		s.log.Warn("account delete rejected", slog.String("account_id", accountId.String()))
		return errors.InvalidCredentials
	}

	vector, err := s.profiles.GetProfile(ctx, accountId)
	if err != nil && !stderrors.Is(err, errors.NotFound) {
		return fmt.Errorf("snapshot profile: %w", err)
	}
	*tx.Vector = vector

	seen, err := s.profiles.Seen(ctx, accountId)
	if err != nil {
		return fmt.Errorf("snapshot seen set: %w", err)
	}
	*tx.Seen = seen
	return nil
}

func (s *Service) finalizeDelete(ctx context.Context, tx *accountspg.DeleteTransaction) error {
	if err := s.profiles.DeleteAll(ctx, tx.Account.Id); err != nil {
		s.rollbackDelete(ctx, tx)
		return fmt.Errorf("delete profile: %w", err)
	}
	if err := s.repo.Delete(ctx, tx.Account.Id); err != nil {
		s.rollbackDelete(ctx, tx)
		return fmt.Errorf("delete account: %w", err)
	}
	return nil
}

func (s *Service) rollbackDelete(ctx context.Context, tx *accountspg.DeleteTransaction) {
	id := slog.String("account_id", tx.Account.Id.String())
	if len(*tx.Vector) > 0 {
		if err := s.profiles.SetProfile(ctx, tx.Account.Id, *tx.Vector); err != nil {
			s.log.Error("account delete rollback failed", id, slog.String("step", "profile"), slog.Any("error", err))
		}
	}
	if len(*tx.Seen) > 0 {
		if err := s.profiles.MarkSeen(ctx, tx.Account.Id, *tx.Seen...); err != nil {
			s.log.Error("account delete rollback failed", id, slog.String("step", "seen"), slog.Any("error", err))
		}
	}
	s.log.Warn("account delete rolled back", id)
}
