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
	var scores map[mediapg.ItemRef]*scored
	source := "cold_start"
	if len(profile) > 0 {
		source = "personalized"
		if picked, scores, err = s.personalized(ctx, accountId, profile, limit); err != nil {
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
	return s.recommendations(ctx, picked, scores), nil
}

func (s *Service) recommendations(ctx context.Context, picked []mediapg.ItemRef, scores map[mediapg.ItemRef]*scored) []mediapg.Recommendation {
	reasonRefs := make([]mediapg.ItemRef, 0, len(scores))
	for _, sc := range scores {
		if sc.hasReason {
			reasonRefs = append(reasonRefs, sc.because)
		}
	}
	titles := make(map[mediapg.ItemRef]string, len(reasonRefs))
	if len(reasonRefs) > 0 {
		for _, m := range s.hydrator.Hydrate(ctx, reasonRefs) {
			titles[m.Ref()] = m.Title
		}
	}
	matches := buildMatches(scores, titles)

	items := s.hydrator.Hydrate(ctx, picked)
	out := make([]mediapg.Recommendation, len(items))
	for i, m := range items {
		out[i] = mediapg.Recommendation{Media: m, Match: matches[m.Ref()]}
	}
	return out
}

func clampLimit(limit int) int {
	if limit <= 0 {
		return DefaultLimit
	}
	return min(limit, MaxLimit)
}
