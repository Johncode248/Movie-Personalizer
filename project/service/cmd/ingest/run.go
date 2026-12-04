package ingestcmd

import (
	"context"
	stderrors "errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Johncode248/Movie-Personalizer/database/gormdb"
	"github.com/Johncode248/Movie-Personalizer/logger"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/embeddings"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/ingest"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/media"
	"github.com/Johncode248/Movie-Personalizer/variables"
)

func Run() error {
	var (
		types   = flag.String("type", "movie,tv", "comma separated media types: movie, tv")
		sources = flag.String("source", "popular,top_rated", "comma separated TMDB lists: popular, top_rated")
		pages   = flag.Int("pages", 5, "pages per list (20 items each)")
		ids     = flag.String("ids", "", "comma separated TMDB ids to ingest instead of lists")
		workers = flag.Int("workers", 4, "concurrent embedding workers")
		refresh = flag.Bool("refresh", false, "re-embed items that already exist")
		debug   = flag.Bool("debug", false, "verbose logging")
	)
	flag.Parse()

	cfg, err := variables.Load()
	if err != nil {
		return err
	}
	if err := cfg.ForIngest(); err != nil {
		return err
	}
	level := cfg.LogLevel
	if *debug {
		level = "debug"
	}
	log := logger.New(cfg.Env, level)
	slog.SetDefault(log)

	opts, err := buildOptions(*types, *sources, *ids, *pages, *workers, *refresh)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ollama := embeddings.NewOllamaClient(cfg.OllamaURL, cfg.EmbeddingModel, cfg.EmbeddingPrefix)
	if err := ollama.Check(ctx); err != nil {
		return err
	}
	log.Info("ollama ready", slog.String("model", ollama.Model()))

	pool, err := gormdb.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer gormdb.Close(pool)

	repo := embeddings.NewStore(pool)
	runner := ingest.NewService(media.NewTMDBClient(cfg.TMDBAPIKey), ollama, repo, log)

	started := time.Now()
	stats, err := runner.Run(ctx, opts)
	total, countErr := repo.Count(context.Background(), "")
	attrs := []any{
		slog.Int64("embedded", stats.Embedded),
		slog.Int64("skipped", stats.Skipped),
		slog.Int64("failed", stats.Failed),
		slog.Duration("took", time.Since(started).Round(time.Second)),
	}
	if countErr == nil {
		attrs = append(attrs, slog.Int("total_in_index", total))
	}
	log.Info("ingest finished", attrs...)

	if stderrors.Is(err, context.Canceled) {
		log.Warn("ingest interrupted")
		return nil
	}
	return err
}

func buildOptions(types, sources, ids string, pages, workers int, refresh bool) (ingest.Options, error) {
	opts := ingest.Options{Pages: pages, Workers: workers, Refresh: refresh}
	for _, t := range splitList(types) {
		mt, err := mediapg.ParseMediaType(t)
		if err != nil {
			return opts, err
		}
		opts.MediaTypes = append(opts.MediaTypes, mt)
	}
	for _, s := range splitList(sources) {
		if s != "popular" && s != "top_rated" {
			return opts, fmt.Errorf("unknown source %q (use popular or top_rated)", s)
		}
		opts.Sources = append(opts.Sources, s)
	}
	for _, raw := range splitList(ids) {
		id, err := strconv.Atoi(raw)
		if err != nil || id <= 0 {
			return opts, fmt.Errorf("invalid id %q", raw)
		}
		opts.Ids = append(opts.Ids, id)
	}
	if len(opts.MediaTypes) == 0 {
		return opts, stderrors.New("at least one media type is required")
	}
	return opts, nil
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
