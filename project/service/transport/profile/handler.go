package profilegt

import (
	"context"

	"github.com/google/uuid"

	profilepg "github.com/Johncode248/Movie-Personalizer/project/common/profile"
)

type Service interface {
	Taste(ctx context.Context, accountId uuid.UUID) (profilepg.TasteResponse, error)
}

type Handler struct {
	svc Service
}

func New(svc Service) *Handler {
	return &Handler{svc: svc}
}
