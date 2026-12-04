package ingest

import (
	"context"
	"log/slog"

	embeddingspg "github.com/Johncode248/Movie-Personalizer/project/common/embeddings"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

const (
	minOverviewLength = 20
	progressEvery     = 25
)

type outcome int

const (
	outcomeEmbedded outcome = iota
	outcomeSkipped
	outcomeFailed
)

type Catalog interface {
	Details(ctx context.Context, ref mediapg.ItemRef) (mediapg.Media, error)
	List(ctx context.Context, mt mediapg.MediaType, source string, page int) ([]int, error)
}

type Embedder interface {
	Embed(ctx context.Context, text string) ([]float32, error)
}

type Store interface {
	Save(ctx context.Context, embedding embeddingspg.Embedding) error
	Hashes(ctx context.Context, mediaType mediapg.MediaType, ids []int) (map[int]string, error)
}

type Options struct {
	MediaTypes []mediapg.MediaType
	Sources    []string
	Ids        []int
	Pages      int
	Workers    int
	Refresh    bool
}

type Stats struct {
	Embedded int64
	Skipped  int64
	Failed   int64
}

type Service struct {
	catalog  Catalog
	embedder Embedder
	store    Store
	log      *slog.Logger
}

func NewService(catalog Catalog, embedder Embedder, store Store, log *slog.Logger) *Service {
	return &Service{catalog: catalog, embedder: embedder, store: store, log: log}
}
