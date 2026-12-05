package feed

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (s *Service) personalized(ctx context.Context, accountId uuid.UUID, profile []float32, limit int) ([]mediapg.ItemRef, map[mediapg.ItemRef]float64, error) {
	neighbours, err := s.embeddings.Nearest(ctx, profile, limit*overfetch)
	if err != nil {
		return nil, nil, fmt.Errorf("nearest neighbours: %w", err)
	}
	refs := make([]mediapg.ItemRef, len(neighbours))
	similarity := make(map[mediapg.ItemRef]float64, len(neighbours))
	for i, n := range neighbours {
		refs[i] = n.Item()
		similarity[refs[i]] = n.Similarity
	}
	unseen, err := s.profiles.Unseen(ctx, accountId, refs)
	if err != nil {
		return nil, nil, fmt.Errorf("filter seen: %w", err)
	}
	return unseen[:min(len(unseen), limit)], similarity, nil
}
