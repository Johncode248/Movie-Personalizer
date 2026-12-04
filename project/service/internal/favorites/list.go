package favorites

import (
	"context"

	"github.com/google/uuid"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (s *Service) List(ctx context.Context, accountId uuid.UUID, limit, offset int) ([]mediapg.Media, error) {
	favs, err := s.repo.List(ctx, accountId, limit, offset)
	if err != nil {
		return nil, err
	}
	refs := make([]mediapg.ItemRef, len(favs))
	for i, f := range favs {
		refs[i] = f.Item()
	}
	return s.catalog.Hydrate(ctx, refs), nil
}
