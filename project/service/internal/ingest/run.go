package ingest

import (
	"context"
	stderrors "errors"
	"log/slog"
	"sync/atomic"

	"golang.org/x/sync/errgroup"
)

func (r *Service) Run(ctx context.Context, opts Options) (Stats, error) {
	if opts.Workers < 1 {
		return Stats{}, stderrors.New("workers must be at least 1")
	}
	refs, err := r.collect(ctx, opts)
	if err != nil {
		return Stats{}, err
	}
	r.log.Info("ingest started", slog.Int("items", len(refs)), slog.Int("workers", opts.Workers), slog.Bool("refresh", opts.Refresh))

	existing, err := r.existing(ctx, refs)
	if err != nil {
		return Stats{}, err
	}

	var stats Stats
	var processed atomic.Int64
	total := len(refs)

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(opts.Workers)
	for _, ref := range refs {
		g.Go(func() error {
			if gctx.Err() != nil {
				return nil
			}
			outcome := r.process(gctx, ref, existing[ref], opts.Refresh)
			switch outcome {
			case outcomeEmbedded:
				atomic.AddInt64(&stats.Embedded, 1)
			case outcomeSkipped:
				atomic.AddInt64(&stats.Skipped, 1)
			case outcomeFailed:
				atomic.AddInt64(&stats.Failed, 1)
			}
			if n := processed.Add(1); n%progressEvery == 0 || int(n) == total {
				r.log.Info("ingest progress",
					slog.Int64("done", n), slog.Int("total", total),
					slog.Int64("embedded", atomic.LoadInt64(&stats.Embedded)),
					slog.Int64("skipped", atomic.LoadInt64(&stats.Skipped)),
					slog.Int64("failed", atomic.LoadInt64(&stats.Failed)))
			}
			return nil
		})
	}
	_ = g.Wait()

	if err := ctx.Err(); err != nil {
		return stats, err
	}
	return stats, nil
}
