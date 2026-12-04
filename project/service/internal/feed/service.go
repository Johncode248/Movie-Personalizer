package feed

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	embeddingspg "github.com/Johncode248/Movie-Personalizer/project/common/embeddings"
	eventspg "github.com/Johncode248/Movie-Personalizer/project/common/events"
	favoritespg "github.com/Johncode248/Movie-Personalizer/project/common/favorites"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

const (
	DefaultLimit        = 20
	MaxLimit            = 50
	candidateMultiplier = 8
	maxCandidates       = 400
	mmrLambda           = 0.7
	historyLimit        = 500
	seenRebuildLimit    = 5000
	fillMultiplier      = 3
	likesForReason      = 40
	reasonThreshold     = 0.6
)

type Embeddings interface {
	Get(ctx context.Context, ref mediapg.ItemRef) ([]float32, error)
	Nearest(ctx context.Context, query []float32, limit int) ([]embeddingspg.Embedding, error)
	Random(ctx context.Context, limit int) ([]mediapg.ItemRef, error)
	Many(ctx context.Context, refs []mediapg.ItemRef) (map[mediapg.ItemRef][]float32, error)
}

type Likes interface {
	List(ctx context.Context, accountId uuid.UUID, limit, offset int) ([]favoritespg.Favorite, error)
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
	likes      Likes
	profiles   Profiles
	trending   Trending
	hydrator   Hydrator
	log        *slog.Logger
}

func NewService(e Embeddings, h History, l Likes, p Profiles, t Trending, hy Hydrator, log *slog.Logger) *Service {
	return &Service{embeddings: e, history: h, likes: l, profiles: p, trending: t, hydrator: hy, log: log}
}
