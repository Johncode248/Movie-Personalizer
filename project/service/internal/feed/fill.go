package feed

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (s *Service) fill(ctx context.Context, accountId uuid.UUID, picked []mediapg.ItemRef, limit int) ([]mediapg.ItemRef, error) {
	have := make(map[mediapg.ItemRef]struct{}, limit)
	for _, r := range picked {
		have[r] = struct{}{}
	}
	batch := limit * overfetch
	for offset := 0; len(picked) < limit; offset += batch {
		refs, err := s.embeddings.List(ctx, "", batch, offset)
		if err != nil {
			return nil, fmt.Errorf("list embeddings: %w", err)
		}
		if len(refs) == 0 {
			break
		}
		candidates := make([]mediapg.ItemRef, 0, len(refs))
		for _, r := range refs {
			if _, ok := have[r]; !ok {
				candidates = append(candidates, r)
			}
		}
		unseen, err := s.profiles.Unseen(ctx, accountId, candidates)
		if err != nil {
			return nil, fmt.Errorf("filter seen: %w", err)
		}
		for _, r := range unseen {
			if len(picked) >= limit {
				break
			}
			picked = append(picked, r)
		}
	}
	return picked, nil
}
