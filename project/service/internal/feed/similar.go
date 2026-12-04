package feed

import (
	"context"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (s *Service) Similar(ctx context.Context, ref mediapg.ItemRef, limit int) ([]mediapg.Media, error) {
	limit = clampLimit(limit)
	vec, err := s.embeddings.Get(ctx, ref)
	if err != nil {
		return nil, err
	}
	candidates, err := s.embeddings.Nearest(ctx, vec, limit+1)
	if err != nil {
		return nil, err
	}
	refs := make([]mediapg.ItemRef, 0, limit)
	for _, c := range candidates {
		if c.Item() != ref && len(refs) < limit {
			refs = append(refs, c.Item())
		}
	}
	return s.hydrator.Hydrate(ctx, refs), nil
}
