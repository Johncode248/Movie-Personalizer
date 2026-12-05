package feed

import (
	"context"
	stderrors "errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (s *Service) Feed(ctx context.Context, accountId uuid.UUID, limit int) ([]mediapg.Recommendation, error) {
	limit = clampLimit(limit)

	profile, err := s.profiles.GetProfile(ctx, accountId)
	if stderrors.Is(err, errors.NotFound) {
		profile, err = s.rebuild(ctx, accountId)
	}
	if err != nil {
		return nil, fmt.Errorf("load profile: %w", err)
	}

	var picked []mediapg.ItemRef
	var similarity map[mediapg.ItemRef]float64
	source := "cold_start"
	if len(profile) > 0 {
		source = "personalized"
		if picked, similarity, err = s.personalized(ctx, accountId, profile, limit); err != nil {
			return nil, err
		}
	}
	if len(picked) < limit {
		if picked, err = s.fill(ctx, accountId, picked, limit); err != nil {
			return nil, err
		}
	}
	if err := s.profiles.MarkShown(ctx, accountId, picked...); err != nil {
		s.log.Warn("mark shown failed", slog.Any("error", err))
	}
	s.log.Info("feed served",
		slog.String("account_id", accountId.String()),
		slog.String("source", source),
		slog.Int("items", len(picked)))
	return s.recommendations(ctx, picked, similarity), nil
}

func (s *Service) recommendations(ctx context.Context, picked []mediapg.ItemRef, similarity map[mediapg.ItemRef]float64) []mediapg.Recommendation {
	items := s.hydrator.Hydrate(ctx, picked)
	out := make([]mediapg.Recommendation, len(items))
	for i, m := range items {
		out[i] = mediapg.Recommendation{Media: m}
		if sim, ok := similarity[m.Ref()]; ok {
			out[i].Match = mediapg.NewMatch(sim)
		}
	}
	return out
}

func clampLimit(limit int) int {
	if limit <= 0 {
		return DefaultLimit
	}
	return min(limit, MaxLimit)
}
