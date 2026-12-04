package media

import (
	"context"
	stderrors "errors"
	"log/slog"

	"golang.org/x/sync/errgroup"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (s *Service) Hydrate(ctx context.Context, refs []mediapg.ItemRef) []mediapg.Media {
	results := make([]*mediapg.Media, len(refs))

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(hydrateWorkers)
	for i, ref := range refs {
		g.Go(func() error {
			media, err := s.Get(gctx, ref)
			if err != nil {
				if !stderrors.Is(err, errors.NotFound) {
					s.log.Warn("hydrate failed", slog.String("item", ref.Key()), slog.Any("error", err))
				}
				return nil
			}
			results[i] = &media
			return nil
		})
	}
	_ = g.Wait()

	out := make([]mediapg.Media, 0, len(refs))
	for _, m := range results {
		if m != nil {
			out = append(out, *m)
		}
	}
	return out
}
