package feed

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (s *Service) fill(ctx context.Context, accountId uuid.UUID, picked []mediapg.ItemRef, limit int) ([]mediapg.ItemRef, error) {
	trending, err := s.trending.Trending(ctx, limit*fillMultiplier)
	if err != nil {
		return nil, fmt.Errorf("trending: %w", err)
	}
	random, err := s.embeddings.Random(ctx, limit*fillMultiplier)
	if err != nil {
		return nil, fmt.Errorf("random sample: %w", err)
	}

	have := make(map[mediapg.ItemRef]struct{}, limit)
	for _, r := range picked {
		have[r] = struct{}{}
	}
	var pool []mediapg.ItemRef
	for _, r := range append(trending, random...) {
		if _, ok := have[r]; !ok {
			have[r] = struct{}{}
			pool = append(pool, r)
		}
	}

	unseen, err := s.profiles.Unseen(ctx, accountId, pool)
	if err != nil {
		return nil, fmt.Errorf("filter seen: %w", err)
	}
	for _, r := range unseen {
		if len(picked) >= limit {
			break
		}
		picked = append(picked, r)
	}
	return picked, nil
}
