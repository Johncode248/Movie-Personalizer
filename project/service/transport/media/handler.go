package mediagt

import (
	"context"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type Service interface {
	Get(ctx context.Context, ref mediapg.ItemRef) (mediapg.Media, error)
	Search(ctx context.Context, query string) ([]mediapg.Media, error)
}

type Handler struct {
	svc Service
}

func New(svc Service) *Handler {
	return &Handler{svc: svc}
}
