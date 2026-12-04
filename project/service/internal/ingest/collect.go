package ingest

import (
	"context"
	stderrors "errors"
	"fmt"
	"log/slog"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (r *Service) collect(ctx context.Context, opts Options) ([]mediapg.ItemRef, error) {
	seen := make(map[mediapg.ItemRef]struct{})
	var refs []mediapg.ItemRef
	add := func(ref mediapg.ItemRef) {
		if _, ok := seen[ref]; !ok {
			seen[ref] = struct{}{}
			refs = append(refs, ref)
		}
	}

	if len(opts.Ids) > 0 {
		for _, mt := range opts.MediaTypes {
			for _, id := range opts.Ids {
				add(mediapg.ItemRef{TMDBId: id, MediaType: mt})
			}
		}
		return refs, nil
	}

	if opts.Pages < 1 {
		return nil, stderrors.New("pages must be at least 1")
	}
	for _, mt := range opts.MediaTypes {
		for _, source := range opts.Sources {
			for page := 1; page <= opts.Pages; page++ {
				ids, err := r.catalog.List(ctx, mt, source, page)
				if err != nil {
					return nil, fmt.Errorf("list %s/%s page %d: %w", mt, source, page, err)
				}
				for _, id := range ids {
					add(mediapg.ItemRef{TMDBId: id, MediaType: mt})
				}
			}
			r.log.Info("catalog listed", slog.String("type", string(mt)), slog.String("source", source), slog.Int("collected", len(refs)))
		}
	}
	return refs, nil
}

func (r *Service) existing(ctx context.Context, refs []mediapg.ItemRef) (map[mediapg.ItemRef]string, error) {
	byType := make(map[mediapg.MediaType][]int)
	for _, ref := range refs {
		byType[ref.MediaType] = append(byType[ref.MediaType], ref.TMDBId)
	}
	out := make(map[mediapg.ItemRef]string, len(refs))
	for mt, ids := range byType {
		hashes, err := r.store.Hashes(ctx, mt, ids)
		if err != nil {
			return nil, fmt.Errorf("load existing hashes: %w", err)
		}
		for id, h := range hashes {
			out[mediapg.ItemRef{TMDBId: id, MediaType: mt}] = h
		}
	}
	return out, nil
}
