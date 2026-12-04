package favorites

import (
	"context"
	stderrors "errors"
	"log/slog"

	"github.com/google/uuid"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
	eventspg "github.com/Johncode248/Movie-Personalizer/project/common/events"
	favoritespg "github.com/Johncode248/Movie-Personalizer/project/common/favorites"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (s *Service) Create(ctx context.Context, accountId uuid.UUID, ref mediapg.ItemRef) error {
	tx := favoritespg.NewCreateTransaction()
	if err := s.initiateCreate(ctx, tx, accountId, ref); err != nil {
		return err
	}
	return s.finalizeCreate(ctx, tx)
}

func (s *Service) initiateCreate(ctx context.Context, tx *favoritespg.CreateTransaction, accountId uuid.UUID, ref mediapg.ItemRef) error {
	media, err := s.catalog.Get(ctx, ref)
	if err != nil {
		return err
	}
	*tx.Media = media
	tx.Favorite.AccountId = accountId
	tx.Favorite.TMDBId = ref.TMDBId
	tx.Favorite.MediaType = ref.MediaType
	return nil
}

func (s *Service) finalizeCreate(ctx context.Context, tx *favoritespg.CreateTransaction) error {
	item := tx.Favorite.Item()
	if err := s.repo.Create(ctx, tx.Favorite.AccountId, item); err != nil {
		if stderrors.Is(err, errors.Conflict) {
			return nil
		}
		return err
	}
	if err := s.recorder.Record(ctx, tx.Favorite.AccountId, item, eventspg.EventLike); err != nil {
		s.rollbackCreate(ctx, tx)
		return err
	}
	return nil
}

func (s *Service) rollbackCreate(ctx context.Context, tx *favoritespg.CreateTransaction) {
	item := tx.Favorite.Item()
	if _, err := s.repo.Delete(ctx, tx.Favorite.AccountId, item); err != nil {
		s.log.Error("favorite create rollback failed", slog.String("item", item.Key()), slog.Any("error", err))
	}
}
