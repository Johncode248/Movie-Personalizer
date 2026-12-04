package events

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	eventspg "github.com/Johncode248/Movie-Personalizer/project/common/events"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type Embeddings interface {
	Get(ctx context.Context, ref mediapg.ItemRef) ([]float32, error)
}

type Profiles interface {
	UpdateProfile(ctx context.Context, accountId uuid.UUID, update func(current []float32) []float32) error
	MarkSeen(ctx context.Context, accountId uuid.UUID, refs ...mediapg.ItemRef) error
	Forget(ctx context.Context, accountId uuid.UUID, refs ...mediapg.ItemRef) error
	SetProfile(ctx context.Context, accountId uuid.UUID, v []float32) error
	ClearProfile(ctx context.Context, accountId uuid.UUID) error
}

type Publisher interface {
	Publish(ctx context.Context, e eventspg.Event) error
}

type Service struct {
	embeddings Embeddings
	profiles   Profiles
	publisher  Publisher
	log        *slog.Logger
}

func NewService(embeddings Embeddings, profiles Profiles, publisher Publisher, log *slog.Logger) *Service {
	return &Service{embeddings: embeddings, profiles: profiles, publisher: publisher, log: log}
}
