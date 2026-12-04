package accounts

import (
	"context"

	"github.com/google/uuid"

	accountspg "github.com/Johncode248/Movie-Personalizer/project/common/accounts"
)

func (s *Service) Get(ctx context.Context, id uuid.UUID) (accountspg.Account, error) {
	return s.repo.GetById(ctx, id)
}
