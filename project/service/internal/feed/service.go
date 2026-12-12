package feed

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	embeddingspg "github.com/Johncode248/Movie-Personalizer/project/common/embeddings"
	eventspg "github.com/Johncode248/Movie-Personalizer/project/common/events"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

const (
	DefaultLimit     = 20
	MaxLimit         = 50
	overfetch        = 8
	historyLimit     = 500
	seenRebuildLimit = 5000
	fillMultiplier   = 3
)

type Embeddings interface {
	Get(ctx context.Context, ref mediapg.ItemRef) ([]float32, error)
	Nearest(ctx context.Context, query []float32, limit int) ([]embeddingspg.Neighbor, error)
	List(ctx context.Context, mediaType mediapg.MediaType, limit, offset int) ([]mediapg.ItemRef, error)
}

type History interface {
	History(ctx context.Context, accountId uuid.UUID, limit int) ([]eventspg.HistoryEntry, error)
	SeenRefs(ctx context.Context, accountId uuid.UUID, limit int) ([]mediapg.ItemRef, error)
}

type Profiles interface {
	GetProfile(ctx context.Context, accountId uuid.UUID) ([]float32, error)
	SetProfile(ctx context.Context, accountId uuid.UUID, v []float32) error
	Unseen(ctx context.Context, accountId uuid.UUID, refs []mediapg.ItemRef) ([]mediapg.ItemRef, error)
	MarkSeen(ctx context.Context, accountId uuid.UUID, refs ...mediapg.ItemRef) error
	MarkShown(ctx context.Context, accountId uuid.UUID, refs ...mediapg.ItemRef) error
}

type Hydrator interface {
	Hydrate(ctx context.Context, refs []mediapg.ItemRef) []mediapg.Media
}

type Service struct {
	embeddings Embeddings
	history    History
	profiles   Profiles
	hydrator   Hydrator
	log        *slog.Logger
}

func NewService(e Embeddings, h History, p Profiles, hy Hydrator, log *slog.Logger) *Service {
	return &Service{embeddings: e, history: h, profiles: p, hydrator: hy, log: log}
}
