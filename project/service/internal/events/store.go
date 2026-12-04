package events

import (
	"context"
	stderrors "errors"
	"slices"

	"github.com/google/uuid"
	"gorm.io/gorm"

	databasepg "github.com/Johncode248/Movie-Personalizer/database/common"
	"github.com/Johncode248/Movie-Personalizer/database/gormdb"
	"github.com/Johncode248/Movie-Personalizer/library/errors"
	embeddingspg "github.com/Johncode248/Movie-Personalizer/project/common/embeddings"
	eventspg "github.com/Johncode248/Movie-Personalizer/project/common/events"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type Store struct {
	db *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Insert(ctx context.Context, event eventspg.Event) error {
	err := gormdb.Create(ctx, s.db, &event)
	if stderrors.Is(err, errors.Conflict) || stderrors.Is(err, errors.NotFound) {
		return nil
	}
	return err
}

func (s *Store) History(ctx context.Context, accountId uuid.UUID, limit int) ([]eventspg.HistoryEntry, error) {
	events, err := gormdb.Select[eventspg.Event](ctx, s.db, databasepg.Query{
		Columns: []string{"type", "tmdb_id", "media_type"},
		Where:   map[string]any{"account_id": accountId},
		OrderBy: []databasepg.Order{{Column: "create_time", Direction: databasepg.DirectionDescending}},
		Limit:   limit,
	})
	if err != nil {
		return nil, err
	}
	slices.Reverse(events)

	vectors, err := s.vectors(ctx, events)
	if err != nil {
		return nil, err
	}
	entries := make([]eventspg.HistoryEntry, 0, len(events))
	for _, e := range events {
		if vec, ok := vectors[e.Item()]; ok {
			entries = append(entries, eventspg.HistoryEntry{Type: e.Type, Embedding: vec})
		}
	}
	return entries, nil
}

func (s *Store) List(ctx context.Context, accountId uuid.UUID, typ eventspg.EventType, limit int) ([]eventspg.Event, error) {
	return gormdb.Select[eventspg.Event](ctx, s.db, databasepg.Query{
		Where:   map[string]any{"account_id": accountId, "type": string(typ)},
		OrderBy: []databasepg.Order{{Column: "create_time", Direction: databasepg.DirectionDescending}},
		Limit:   limit,
	})
}

func (s *Store) Count(ctx context.Context, accountId uuid.UUID, typ eventspg.EventType) (int, error) {
	return gormdb.Count[eventspg.Event](ctx, s.db, databasepg.Query{
		Where: map[string]any{"account_id": accountId, "type": string(typ)},
	})
}

func (s *Store) SeenRefs(ctx context.Context, accountId uuid.UUID, limit int) ([]mediapg.ItemRef, error) {
	rows, err := gormdb.Select[eventspg.Event](ctx, s.db, databasepg.Query{
		Columns:  []string{"tmdb_id", "media_type"},
		Distinct: true,
		Where:    map[string]any{"account_id": accountId},
		Limit:    limit,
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

func (s *Store) vectors(ctx context.Context, events []eventspg.Event) (map[mediapg.ItemRef][]float32, error) {
	idsByType := make(map[mediapg.MediaType][]int)
	for _, e := range events {
		idsByType[e.MediaType] = append(idsByType[e.MediaType], e.TMDBId)
	}

	out := make(map[mediapg.ItemRef][]float32)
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
