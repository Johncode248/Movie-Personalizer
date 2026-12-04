package feed

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"github.com/Johncode248/Movie-Personalizer/library/vector"
)

func (s *Service) rebuild(ctx context.Context, accountId uuid.UUID) ([]float32, error) {
	entries, err := s.history.History(ctx, accountId, historyLimit)
	if err != nil {
		return nil, err
	}
	var profile []float32
	for _, e := range entries {
		profile = vector.Blend(profile, e.Embedding, e.Type.Weight())
	}
	seen, err := s.history.SeenRefs(ctx, accountId, seenRebuildLimit)
	if err != nil {
		return nil, err
	}
	if err := s.profiles.MarkSeen(ctx, accountId, seen...); err != nil {
		return nil, err
	}
	if len(profile) > 0 {
		if err := s.profiles.SetProfile(ctx, accountId, profile); err != nil {
			return nil, err
		}
		s.log.Info("profile rebuilt from history",
			slog.String("account_id", accountId.String()), slog.Int("events", len(entries)))
	}
	return profile, nil
}
