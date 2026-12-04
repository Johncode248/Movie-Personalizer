package catalog

import (
	"context"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type Index interface {
	List(ctx context.Context, mediaType mediapg.MediaType, limit, offset int) ([]mediapg.ItemRef, error)
	Count(ctx context.Context, mediaType mediapg.MediaType) (int, error)
}

type Hydrator interface {
	Hydrate(ctx context.Context, refs []mediapg.ItemRef) []mediapg.Media
}

type Service struct {
	index    Index
	hydrator Hydrator
}

func NewService(index Index, hydrator Hydrator) *Service {
	return &Service{index: index, hydrator: hydrator}
}
