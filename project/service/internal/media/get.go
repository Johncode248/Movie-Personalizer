package media

import (
	"context"
	"log/slog"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func cacheKey(ref mediapg.ItemRef) string {
	return "media:" + ref.Key()
}

func (s *Service) Get(ctx context.Context, ref mediapg.ItemRef) (mediapg.Media, error) {
	var cached mediapg.Media
	ok, err := s.cache.GetJSON(ctx, cacheKey(ref), &cached)
	if err != nil {
		s.log.Warn("media cache read failed", slog.String("item", ref.Key()), slog.Any("error", err))
	}
	if ok {
		return cached, nil
	}

	media, err := s.source.Details(ctx, ref)
	if err != nil {
		return mediapg.Media{}, err
	}
	if err := s.cache.SetJSON(ctx, cacheKey(ref), media, cacheTTL); err != nil {
		s.log.Warn("media cache write failed", slog.String("item", ref.Key()), slog.Any("error", err))
	}
	return media, nil
}
