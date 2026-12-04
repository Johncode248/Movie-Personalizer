package accounts

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	databasepg "github.com/Johncode248/Movie-Personalizer/database/common"
	"github.com/Johncode248/Movie-Personalizer/database/gormdb"
	accountspg "github.com/Johncode248/Movie-Personalizer/project/common/accounts"
)

type Store struct {
	db *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(ctx context.Context, account *accountspg.Account) error {
	return gormdb.Create(ctx, s.db, account)
}

func (s *Store) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := gormdb.Delete[accountspg.Account](ctx, s.db, databasepg.Query{
		Where: map[string]any{"id": id},
	})
	return err
}

func (s *Store) GetByEmail(ctx context.Context, email string) (accountspg.Account, error) {
	return gormdb.First[accountspg.Account](ctx, s.db, databasepg.Query{
		Where: map[string]any{"email": strings.ToLower(email)},
	})
}

func (s *Store) GetById(ctx context.Context, id uuid.UUID) (accountspg.Account, error) {
	return gormdb.First[accountspg.Account](ctx, s.db, databasepg.Query{
		Where: map[string]any{"id": id},
	})
}
