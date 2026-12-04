package events

import (
	"context"
	stderrors "errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
	"github.com/Johncode248/Movie-Personalizer/library/vector"
	eventspg "github.com/Johncode248/Movie-Personalizer/project/common/events"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (s *Service) Record(ctx context.Context, accountId uuid.UUID, ref mediapg.ItemRef, typ eventspg.EventType) error {
	tx := eventspg.NewRecordTransaction()
	if err := s.initiateRecord(ctx, tx, accountId, ref, typ); err != nil {
		return err
	}
	if err := s.finalizeRecord(ctx, tx); err != nil {
		return err
	}
	s.log.Info("event recorded",
		slog.String("account_id", accountId.String()),
		slog.String("item", ref.Key()),
		slog.String("type", string(typ)))
	return nil
}

func (s *Service) initiateRecord(ctx context.Context, tx *eventspg.RecordTransaction, accountId uuid.UUID, ref mediapg.ItemRef, typ eventspg.EventType) error {
	*tx.Event = eventspg.NewEvent(accountId, ref, typ)
	if typ.Weight() == 0 {
		return nil
	}
	item, err := s.embeddings.Get(ctx, ref)
	if stderrors.Is(err, errors.NotFound) {
		s.log.Debug("item has no embedding, profile unchanged", slog.String("item", ref.Key()))
		return nil
	}
	if err != nil {
		return fmt.Errorf("load embedding: %w", err)
	}
	*tx.Embedding = item
	return nil
}

func (s *Service) finalizeRecord(ctx context.Context, tx *eventspg.RecordTransaction) error {
	event := tx.Event
	if len(*tx.Embedding) > 0 {
		err := s.profiles.UpdateProfile(ctx, event.AccountId, func(current []float32) []float32 {
			*tx.Previous = append([]float32(nil), current...)
			return vector.Blend(current, *tx.Embedding, event.Type.Weight())
		})
		if err != nil {
			return fmt.Errorf("update profile: %w", err)
		}
	}
	if err := s.profiles.MarkSeen(ctx, event.AccountId, event.Item()); err != nil {
		s.rollbackProfile(ctx, tx)
		return fmt.Errorf("mark seen: %w", err)
	}
	if err := s.publisher.Publish(ctx, *event); err != nil {
		s.rollbackSeen(ctx, tx)
		s.rollbackProfile(ctx, tx)
		return fmt.Errorf("publish event: %w", err)
	}
	return nil
}

func (s *Service) rollbackSeen(ctx context.Context, tx *eventspg.RecordTransaction) {
	if err := s.profiles.Forget(ctx, tx.Event.AccountId, tx.Event.Item()); err != nil {
		s.log.Error("event rollback failed", slog.String("step", "seen"), slog.Any("error", err))
	}
}

func (s *Service) rollbackProfile(ctx context.Context, tx *eventspg.RecordTransaction) {
	if len(*tx.Embedding) == 0 {
		return
	}
	var err error
	if len(*tx.Previous) > 0 {
		err = s.profiles.SetProfile(ctx, tx.Event.AccountId, *tx.Previous)
	} else {
		err = s.profiles.ClearProfile(ctx, tx.Event.AccountId)
	}
	if err != nil {
		s.log.Error("event rollback failed", slog.String("step", "profile"), slog.Any("error", err))
	}
}
