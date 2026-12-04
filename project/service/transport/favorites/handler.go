package favoritesgt

import (
	"context"

	"github.com/google/uuid"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type Service interface {
	Create(ctx context.Context, accountId uuid.UUID, ref mediapg.ItemRef) error
	Delete(ctx context.Context, accountId uuid.UUID, ref mediapg.ItemRef) error
	List(ctx context.Context, accountId uuid.UUID, limit, offset int) ([]mediapg.Media, error)
	Refs(ctx context.Context, accountId uuid.UUID) ([]mediapg.ItemRef, error)
}

type Handler struct {
	svc Service
}

func New(svc Service) *Handler {
	return &Handler{svc: svc}
}
