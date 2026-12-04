package cataloggt

import (
	"context"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type Service interface {
	List(ctx context.Context, mediaType mediapg.MediaType, page, limit int) (mediapg.PageResponse, error)
}

type Handler struct {
	svc Service
}

func New(svc Service) *Handler {
	return &Handler{svc: svc}
}
