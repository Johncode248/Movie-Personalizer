package identities

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	databasepg "github.com/Johncode248/Movie-Personalizer/database/common"
	"github.com/Johncode248/Movie-Personalizer/database/gormdb"
	identitiespg "github.com/Johncode248/Movie-Personalizer/project/common/identities"
)

type Store struct {
	db *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(ctx context.Context, identity *identitiespg.Identity) error {
	return gormdb.Create(ctx, s.db, identity)
}

func (s *Store) Get(ctx context.Context, accountId uuid.UUID) (identitiespg.Identity, error) {
	return gormdb.First[identitiespg.Identity](ctx, s.db, databasepg.Query{
		Where: map[string]any{"account_id": accountId},
	})
}
