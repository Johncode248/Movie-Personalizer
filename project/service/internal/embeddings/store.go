package embeddings

import (
	"context"
	stderrors "errors"

	"gorm.io/gorm"

	databasepg "github.com/Johncode248/Movie-Personalizer/database/common"
	"github.com/Johncode248/Movie-Personalizer/database/gormdb"
	"github.com/Johncode248/Movie-Personalizer/library/errors"
	embeddingspg "github.com/Johncode248/Movie-Personalizer/project/common/embeddings"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

const (
	minEfSearch = 40
	maxEfSearch = 1000
)

type Store struct {
	db *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Save(ctx context.Context, embedding embeddingspg.Embedding) error {
	err := gormdb.Create(ctx, s.db, &embedding)
	if !stderrors.Is(err, errors.Conflict) {
		return err
	}
	_, err = gormdb.Update[embeddingspg.Embedding](ctx, s.db, databasepg.Query{
		Where: map[string]any{"media_type": string(embedding.MediaType), "tmdb_id": embedding.TMDBId},
	}, map[string]any{"embedding": embedding.Embedding, "content_hash": embedding.ContentHash})
	return err
}

func (s *Store) Hashes(ctx context.Context, mediaType mediapg.MediaType, ids []int) (map[int]string, error) {
	rows, err := gormdb.Select[embeddingspg.Embedding](ctx, s.db, databasepg.Query{
		Columns: []string{"tmdb_id", "content_hash"},
		Where:   map[string]any{"media_type": string(mediaType), "tmdb_id": ids},
	})
	if err != nil {
		return nil, err
	}
	out := make(map[int]string, len(rows))
	for _, row := range rows {
		out[row.TMDBId] = row.ContentHash
	}
	return out, nil
}

func (s *Store) Get(ctx context.Context, ref mediapg.ItemRef) ([]float32, error) {
	row, err := gormdb.First[embeddingspg.Embedding](ctx, s.db, databasepg.Query{
		Columns: []string{"embedding"},
		Where:   map[string]any{"media_type": string(ref.MediaType), "tmdb_id": ref.TMDBId},
	})
	if err != nil {
		return nil, err
	}
	return row.Embedding, nil
}

func (s *Store) Count(ctx context.Context, mediaType mediapg.MediaType) (int, error) {
	return gormdb.Count[embeddingspg.Embedding](ctx, s.db, databasepg.Query{Where: typeFilter(mediaType)})
}

func (s *Store) List(ctx context.Context, mediaType mediapg.MediaType, limit, offset int) ([]mediapg.ItemRef, error) {
	rows, err := gormdb.Select[embeddingspg.Embedding](ctx, s.db, databasepg.Query{
		Columns: []string{"tmdb_id", "media_type"},
		Where:   typeFilter(mediaType),
		OrderBy: []databasepg.Order{
			{Column: "media_type", Direction: databasepg.DirectionAscending},
			{Column: "tmdb_id", Direction: databasepg.DirectionAscending},
		},
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	refs := make([]mediapg.ItemRef, len(rows))
	for i, row := range rows {
		refs[i] = row.Item()
	}
	return refs, nil
}

func typeFilter(mediaType mediapg.MediaType) map[string]any {
	if mediaType == "" {
		return nil
	}
	return map[string]any{"media_type": string(mediaType)}
}

func (s *Store) Nearest(ctx context.Context, query []float32, limit int) ([]embeddingspg.Embedding, error) {
	return gormdb.Search[embeddingspg.Embedding](ctx, s.db, databasepg.Search{
		Query: databasepg.Query{Limit: limit},
		Nearest: databasepg.Nearest{
			Column:   "embedding",
			Vector:   embeddingspg.Vector(query),
			EfSearch: min(max(limit, minEfSearch), maxEfSearch),
		},
	})
}

func (s *Store) Random(ctx context.Context, limit int) ([]mediapg.ItemRef, error) {
	rows, err := gormdb.Select[embeddingspg.Embedding](ctx, s.db, databasepg.Query{
		Columns: []string{"tmdb_id", "media_type"},
		Random:  true,
		Limit:   limit,
	})
	if err != nil {
		return nil, err
	}
	refs := make([]mediapg.ItemRef, len(rows))
	for i, row := range rows {
		refs[i] = row.Item()
	}
	return refs, nil
}

func (s *Store) Many(ctx context.Context, refs []mediapg.ItemRef) (map[mediapg.ItemRef][]float32, error) {
	idsByType := make(map[mediapg.MediaType][]int)
	for _, ref := range refs {
		idsByType[ref.MediaType] = append(idsByType[ref.MediaType], ref.TMDBId)
	}
	out := make(map[mediapg.ItemRef][]float32, len(refs))
	for mediaType, ids := range idsByType {
		rows, err := gormdb.Select[embeddingspg.Embedding](ctx, s.db, databasepg.Query{
			Columns: []string{"tmdb_id", "media_type", "embedding"},
			Where:   map[string]any{"media_type": string(mediaType), "tmdb_id": ids},
		})
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			out[row.Item()] = row.Embedding
		}
	}
	return out, nil
}
