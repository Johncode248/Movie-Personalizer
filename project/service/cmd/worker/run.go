package worker

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Johncode248/Movie-Personalizer/database/gormdb"
	"github.com/Johncode248/Movie-Personalizer/database/redisdb"
	"github.com/Johncode248/Movie-Personalizer/logger"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/events"
	"github.com/Johncode248/Movie-Personalizer/variables"
)

func Run() error {
	cfg, err := variables.Load()
	if err != nil {
		return err
	}
	if err := cfg.ForWorker(); err != nil {
		return err
	}
	log := logger.New(cfg.Env, cfg.LogLevel)
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := gormdb.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer gormdb.Close(pool)

	rdb, err := redisdb.Connect(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		return err
	}
	defer rdb.Close()

	consumer := events.NewConsumer(redisdb.NewEventStream(rdb), events.NewStore(pool), redisdb.NewTrendingStore(rdb), log)
	return consumer.Run(ctx)
}
