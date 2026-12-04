package feedgt

import (
	"context"

	"github.com/google/uuid"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type Service interface {
	Feed(ctx context.Context, accountId uuid.UUID, limit int) ([]mediapg.Recommendation, error)
	Similar(ctx context.Context, ref mediapg.ItemRef, limit int) ([]mediapg.Media, error)
	Trending(ctx context.Context, limit int) ([]mediapg.Media, error)
}

type Handler struct {
	svc Service
}

func New(svc Service) *Handler {
	return &Handler{svc: svc}
}
