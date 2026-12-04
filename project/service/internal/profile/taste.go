package profile

import (
	"context"
	"sort"

	"github.com/google/uuid"

	eventspg "github.com/Johncode248/Movie-Personalizer/project/common/events"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
	profilepg "github.com/Johncode248/Movie-Personalizer/project/common/profile"
)

const (
	genreSample = 200
	topGenres   = 6
)

func (s *Service) Taste(ctx context.Context, accountId uuid.UUID) (profilepg.TasteResponse, error) {
	likes, err := s.favorites.Count(ctx, accountId)
	if err != nil {
		return profilepg.TasteResponse{}, err
	}
	hidden, err := s.events.Count(ctx, accountId, eventspg.EventDislike)
	if err != nil {
		return profilepg.TasteResponse{}, err
	}

	favorites, err := s.favorites.List(ctx, accountId, genreSample, 0)
	if err != nil {
		return profilepg.TasteResponse{}, err
	}
	likedRefs := make([]mediapg.ItemRef, len(favorites))
	for i, f := range favorites {
		likedRefs[i] = f.Item()
	}

	dislikes, err := s.events.List(ctx, accountId, eventspg.EventDislike, genreSample)
	if err != nil {
		return profilepg.TasteResponse{}, err
	}
	hiddenRefs := make([]mediapg.ItemRef, len(dislikes))
	for i, e := range dislikes {
		hiddenRefs[i] = e.Item()
	}

	return profilepg.TasteResponse{
		Likes:   likes,
		Hidden:  hidden,
		Liked:   s.genres(ctx, likedRefs),
		Avoided: s.genres(ctx, hiddenRefs),
	}, nil
}

func (s *Service) genres(ctx context.Context, refs []mediapg.ItemRef) []profilepg.GenreScore {
	counts := make(map[string]int)
	for _, m := range s.hydrator.Hydrate(ctx, refs) {
		for _, g := range m.Genres {
			counts[g.Name]++
		}
	}
	out := make([]profilepg.GenreScore, 0, len(counts))
	for name, n := range counts {
		out = append(out, profilepg.GenreScore{Name: name, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	return out[:min(len(out), topGenres)]
}
