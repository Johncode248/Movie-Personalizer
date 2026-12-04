package authorization

import (
	"context"
	"fmt"
	"time"

	authorizationpg "github.com/Johncode248/Movie-Personalizer/project/common/authorization"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/credentials"
)

func (s *Service) initiateSession(tx *authorizationpg.SessionTransaction) error {
	access, accessExpires, err := s.issuer.Issue(tx.Account.Id)
	if err != nil {
		return err
	}
	refresh, refreshHash, err := credentials.NewRefreshToken()
	if err != nil {
		return fmt.Errorf("generate refresh token: %w", err)
	}
	refreshExpires := time.Now().Add(s.refreshTTL)

	tx.Session.AccountId = tx.Account.Id
	tx.Session.TokenHash = refreshHash
	tx.Session.ExpiresAt = refreshExpires
	tx.Response.AccessToken = access
	tx.Response.AccessExpiresAt = accessExpires
	tx.Response.RefreshToken = refresh
	tx.Response.RefreshExpiresAt = refreshExpires
	return nil
}

func (s *Service) finalizeSession(ctx context.Context, tx *authorizationpg.SessionTransaction) error {
	if err := s.tokens.Create(ctx, tx.Session); err != nil {
		return fmt.Errorf("store refresh token: %w", err)
	}
	tx.Response.Account = *tx.Account
	return nil
}
