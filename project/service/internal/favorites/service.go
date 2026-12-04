package favorites

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	eventspg "github.com/Johncode248/Movie-Personalizer/project/common/events"
	favoritespg "github.com/Johncode248/Movie-Personalizer/project/common/favorites"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type Repo interface {
	Create(ctx context.Context, accountId uuid.UUID, ref mediapg.ItemRef) error
	Delete(ctx context.Context, accountId uuid.UUID, ref mediapg.ItemRef) (bool, error)
	List(ctx context.Context, accountId uuid.UUID, limit, offset int) ([]favoritespg.Favorite, error)
	Refs(ctx context.Context, accountId uuid.UUID) ([]mediapg.ItemRef, error)
}

type Recorder interface {
	Record(ctx context.Context, accountId uuid.UUID, ref mediapg.ItemRef, typ eventspg.EventType) error
}

type Catalog interface {
	Get(ctx context.Context, ref mediapg.ItemRef) (mediapg.Media, error)
	Hydrate(ctx context.Context, refs []mediapg.ItemRef) []mediapg.Media
}

type Service struct {
	repo     Repo
	recorder Recorder
	catalog  Catalog
	log      *slog.Logger
}

func NewService(repo Repo, recorder Recorder, catalog Catalog, log *slog.Logger) *Service {
	return &Service{repo: repo, recorder: recorder, catalog: catalog, log: log}
}
