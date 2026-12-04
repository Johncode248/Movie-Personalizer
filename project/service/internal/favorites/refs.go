package favorites

import (
	"context"

	"github.com/google/uuid"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (s *Service) Refs(ctx context.Context, accountId uuid.UUID) ([]mediapg.ItemRef, error) {
	return s.repo.Refs(ctx, accountId)
}
