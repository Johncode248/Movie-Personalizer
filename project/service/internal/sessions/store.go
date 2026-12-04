package sessions

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	databasepg "github.com/Johncode248/Movie-Personalizer/database/common"
	"github.com/Johncode248/Movie-Personalizer/database/gormdb"
	"github.com/Johncode248/Movie-Personalizer/library/errors"
	sessionspg "github.com/Johncode248/Movie-Personalizer/project/common/sessions"
)

type Store struct {
	db *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(ctx context.Context, session *sessionspg.Session) error {
	return gormdb.Create(ctx, s.db, session)
}

func (s *Store) Consume(ctx context.Context, tokenHash string) (sessionspg.Session, error) {
	claimed, err := s.revoke(ctx, databasepg.Query{
		Where: map[string]any{"token_hash": tokenHash, "revoked_at": nil},
	})
	if err != nil {
		return sessionspg.Session{}, err
	}
	session, err := gormdb.First[sessionspg.Session](ctx, s.db, databasepg.Query{
		Where: map[string]any{"token_hash": tokenHash},
	})
	if err != nil {
		return sessionspg.Session{}, err
	}
	if claimed == 0 {
		return session, errors.TokenReused
	}
	return session, nil
}

func (s *Store) Revoke(ctx context.Context, tokenHash string) error {
	_, err := s.revoke(ctx, databasepg.Query{
		Where: map[string]any{"token_hash": tokenHash, "revoked_at": nil},
	})
	return err
}

func (s *Store) RevokeAll(ctx context.Context, accountId uuid.UUID) error {
	_, err := s.revoke(ctx, databasepg.Query{
		Where: map[string]any{"account_id": accountId, "revoked_at": nil},
	})
	return err
}

func (s *Store) revoke(ctx context.Context, q databasepg.Query) (int64, error) {
	return gormdb.Update[sessionspg.Session](ctx, s.db, q, map[string]any{"revoked_at": time.Now().UTC()})
}
