package ingest

import (
	"context"
	"log/slog"
	"strings"

	"github.com/Johncode248/Movie-Personalizer/library/vector"
	embeddingspg "github.com/Johncode248/Movie-Personalizer/project/common/embeddings"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (r *Service) process(ctx context.Context, ref mediapg.ItemRef, knownHash string, refresh bool) outcome {
	log := r.log.With(slog.String("item", ref.Key()))
	if knownHash != "" && !refresh {
		return outcomeSkipped
	}

	media, err := r.catalog.Details(ctx, ref)
	if err != nil {
		if ctx.Err() == nil {
			log.Warn("details fetch failed", slog.Any("error", err))
		}
		return outcomeFailed
	}
	if len(strings.TrimSpace(media.Overview)) < minOverviewLength {
		log.Debug("skipped: overview too short")
		return outcomeSkipped
	}

	text := BuildText(media)
	hash := ContentHash(text)
	if hash == knownHash {
		return outcomeSkipped
	}

	vec, err := r.embedder.Embed(ctx, text)
	if err != nil {
		if ctx.Err() == nil {
			log.Warn("embedding failed", slog.Any("error", err))
		}
		return outcomeFailed
	}

	err = r.store.Save(ctx, embeddingspg.NewEmbedding(ref, vector.Normalize(vec), hash))
	if err != nil {
		log.Error("store embedding failed", slog.Any("error", err))
		return outcomeFailed
	}
	log.Debug("embedded", slog.String("title", media.Title))
	return outcomeEmbedded
}
