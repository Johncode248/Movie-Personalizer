package favorites

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	databasepg "github.com/Johncode248/Movie-Personalizer/database/common"
	"github.com/Johncode248/Movie-Personalizer/database/gormdb"
	favoritespg "github.com/Johncode248/Movie-Personalizer/project/common/favorites"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type Store struct {
	db *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(ctx context.Context, accountId uuid.UUID, ref mediapg.ItemRef) error {
	return gormdb.Create(ctx, s.db, &favoritespg.Favorite{
		AccountId: accountId, TMDBId: ref.TMDBId, MediaType: ref.MediaType,
	})
}

func (s *Store) Delete(ctx context.Context, accountId uuid.UUID, ref mediapg.ItemRef) (bool, error) {
	n, err := gormdb.Delete[favoritespg.Favorite](ctx, s.db, databasepg.Query{
		Where: map[string]any{"account_id": accountId, "tmdb_id": ref.TMDBId, "media_type": string(ref.MediaType)},
	})
	return n > 0, err
}

func (s *Store) List(ctx context.Context, accountId uuid.UUID, limit, offset int) ([]favoritespg.Favorite, error) {
	return gormdb.Select[favoritespg.Favorite](ctx, s.db, databasepg.Query{
		Where:   map[string]any{"account_id": accountId},
		OrderBy: []databasepg.Order{{Column: "create_time", Direction: databasepg.DirectionDescending}, {Column: "tmdb_id"}},
		Limit:   limit,
		Offset:  offset,
	})
}

func (s *Store) Refs(ctx context.Context, accountId uuid.UUID) ([]mediapg.ItemRef, error) {
	rows, err := gormdb.Select[favoritespg.Favorite](ctx, s.db, databasepg.Query{
		Columns: []string{"tmdb_id", "media_type"},
		Where:   map[string]any{"account_id": accountId},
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

func (s *Store) Count(ctx context.Context, accountId uuid.UUID) (int, error) {
	return gormdb.Count[favoritespg.Favorite](ctx, s.db, databasepg.Query{Where: map[string]any{"account_id": accountId}})
}
