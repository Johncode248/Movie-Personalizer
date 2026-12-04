package feed

import (
	"context"
	"log/slog"
	"math"

	"github.com/google/uuid"

	"github.com/Johncode248/Movie-Personalizer/library/vector"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type scored struct {
	similarity float32
	because    mediapg.ItemRef
	hasReason  bool
}

func (s *Service) reasons(ctx context.Context, accountId uuid.UUID, picked map[mediapg.ItemRef][]float32, scores map[mediapg.ItemRef]*scored) {
	favorites, err := s.likes.List(ctx, accountId, likesForReason, 0)
	if err != nil || len(favorites) == 0 {
		if err != nil {
			s.log.Warn("load likes for reasons failed", slog.Any("error", err))
		}
		return
	}
	refs := make([]mediapg.ItemRef, len(favorites))
	for i, f := range favorites {
		refs[i] = f.Item()
	}
	liked, err := s.embeddings.Many(ctx, refs)
	if err != nil {
		s.log.Warn("load liked embeddings failed", slog.Any("error", err))
		return
	}
	for ref, vec := range picked {
		best := float32(reasonThreshold)
		for likedRef, likedVec := range liked {
			if sim := vector.Cosine(vec, likedVec); sim >= best {
				best = sim
				scores[ref].because = likedRef
				scores[ref].hasReason = true
			}
		}
	}
}

func buildMatches(scores map[mediapg.ItemRef]*scored, titles map[mediapg.ItemRef]string) map[mediapg.ItemRef]*mediapg.Match {
	out := make(map[mediapg.ItemRef]*mediapg.Match, len(scores))
	for ref, sc := range scores {
		m := &mediapg.Match{
			Similarity: math.Round(float64(sc.similarity)*1000) / 1000,
			Percent:    int(math.Round(float64(min(max(sc.similarity, 0), 1)) * 100)),
		}
		if sc.hasReason {
			m.Because = titles[sc.because]
		}
		out[ref] = m
	}
	return out
}
