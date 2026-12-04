package media

import (
	"context"
	"log/slog"
	"time"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

const (
	cacheTTL        = 24 * time.Hour
	hydrateWorkers  = 8
	maxSearchLength = 100
)

type Source interface {
	Details(ctx context.Context, ref mediapg.ItemRef) (mediapg.Media, error)
	Search(ctx context.Context, query string, page int) ([]mediapg.Media, error)
}

type Cache interface {
	GetJSON(ctx context.Context, key string, dst any) (bool, error)
	SetJSON(ctx context.Context, key string, value any, ttl time.Duration) error
}

type Service struct {
	source Source
	cache  Cache
	log    *slog.Logger
}

func NewService(source Source, cache Cache, log *slog.Logger) *Service {
	return &Service{source: source, cache: cache, log: log}
}
