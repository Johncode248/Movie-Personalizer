package feed

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/Johncode248/Movie-Personalizer/library/vector"
	embeddingspg "github.com/Johncode248/Movie-Personalizer/project/common/embeddings"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (s *Service) personalized(ctx context.Context, accountId uuid.UUID, profile []float32, limit int) ([]mediapg.ItemRef, map[mediapg.ItemRef]*scored, error) {
	candidates, err := s.embeddings.Nearest(ctx, profile, min(limit*candidateMultiplier, maxCandidates))
	if err != nil {
		return nil, nil, fmt.Errorf("nearest neighbours: %w", err)
	}
	refs := make([]mediapg.ItemRef, len(candidates))
	for i, c := range candidates {
		refs[i] = c.Item()
	}
	unseen, err := s.profiles.Unseen(ctx, accountId, refs)
	if err != nil {
		return nil, nil, fmt.Errorf("filter seen: %w", err)
	}
	allowed := make(map[mediapg.ItemRef]struct{}, len(unseen))
	for _, r := range unseen {
		allowed[r] = struct{}{}
	}

	candidates = slices.DeleteFunc(candidates, func(c embeddingspg.Embedding) bool {
		_, ok := allowed[c.Item()]
		return !ok
	})
	vectors := make([][]float32, len(candidates))
	for i, c := range candidates {
		vectors[i] = c.Embedding
	}

	picked := make([]mediapg.ItemRef, 0, limit)
	pickedVectors := make(map[mediapg.ItemRef][]float32, limit)
	scores := make(map[mediapg.ItemRef]*scored, limit)
	for _, i := range vector.MMR(profile, vectors, limit, mmrLambda) {
		ref := candidates[i].Item()
		picked = append(picked, ref)
		pickedVectors[ref] = vectors[i]
		scores[ref] = &scored{similarity: vector.Cosine(profile, vectors[i])}
	}
	s.reasons(ctx, accountId, pickedVectors, scores)
	return picked, scores, nil
}
