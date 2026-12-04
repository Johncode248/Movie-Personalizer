package authorization

import (
	"context"

	"github.com/Johncode248/Movie-Personalizer/project/service/internal/credentials"
)

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	return s.tokens.Revoke(ctx, credentials.HashRefreshToken(refreshToken))
}
