package feed

import (
	"context"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type Trending interface {
	Trending(ctx context.Context, limit int) ([]mediapg.ItemRef, error)
}

func (s *Service) Trending(ctx context.Context, limit int) ([]mediapg.Media, error) {
	limit = clampLimit(limit)
	refs, err := s.trending.Trending(ctx, limit)
	if err != nil {
		return nil, err
	}
	return s.hydrator.Hydrate(ctx, refs), nil
}
