package favorites

import (
	"context"

	"github.com/google/uuid"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
	favoritespg "github.com/Johncode248/Movie-Personalizer/project/common/favorites"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (s *Service) Delete(ctx context.Context, accountId uuid.UUID, ref mediapg.ItemRef) error {
	tx := favoritespg.NewDeleteTransaction()
	s.initiateDelete(tx, accountId, ref)
	return s.finalizeDelete(ctx, tx)
}

func (s *Service) initiateDelete(tx *favoritespg.DeleteTransaction, accountId uuid.UUID, ref mediapg.ItemRef) {
	tx.Favorite.AccountId = accountId
	tx.Favorite.TMDBId = ref.TMDBId
	tx.Favorite.MediaType = ref.MediaType
}

func (s *Service) finalizeDelete(ctx context.Context, tx *favoritespg.DeleteTransaction) error {
	item := tx.Favorite.Item()
	deleted, err := s.repo.Delete(ctx, tx.Favorite.AccountId, item)
	if err != nil {
		return err
	}
	if !deleted {
		return errors.NotFound
	}
	return nil
}
