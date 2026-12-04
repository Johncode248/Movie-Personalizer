package catalog

import (
	"context"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (s *Service) List(ctx context.Context, mediaType mediapg.MediaType, page, limit int) (mediapg.PageResponse, error) {
	total, err := s.index.Count(ctx, mediaType)
	if err != nil {
		return mediapg.PageResponse{}, err
	}
	refs, err := s.index.List(ctx, mediaType, limit, (page-1)*limit)
	if err != nil {
		return mediapg.PageResponse{}, err
	}
	return mediapg.NewPageResponse(s.hydrator.Hydrate(ctx, refs), page, limit, total), nil
}
