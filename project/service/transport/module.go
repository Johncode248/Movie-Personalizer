package transport

import (
	"context"
	stderrors "errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Johncode248/Movie-Personalizer/database/gormdb"
	"github.com/Johncode248/Movie-Personalizer/database/redisdb"
	"github.com/Johncode248/Movie-Personalizer/logger"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/accounts"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/authorization"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/catalog"
	credentialsint "github.com/Johncode248/Movie-Personalizer/project/service/internal/credentials"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/embeddings"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/events"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/favorites"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/feed"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/identities"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/media"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/profile"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/sessions"
	healthgt "github.com/Johncode248/Movie-Personalizer/project/service/transport/health"
	"github.com/Johncode248/Movie-Personalizer/variables"
	"github.com/Johncode248/Movie-Personalizer/web"
)

const (
	shutdownTimeout   = 15 * time.Second
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 15 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 60 * time.Second
)

func Start() error {
	cfg, err := variables.Load()
	if err != nil {
		return err
	}
	if err := cfg.ForAPI(); err != nil {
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
	log.Info("postgres connected")
	if err := internal.Migrate(ctx, pool); err != nil {
		return err
	}
	log.Info("database migrated")

	rdb, err := redisdb.Connect(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		return err
	}
	defer rdb.Close()
	log.Info("redis connected", slog.String("addr", cfg.RedisAddr))

	embeddingsRepo := embeddings.NewStore(pool)
	eventsRepo := events.NewStore(pool)
	favoritesRepo := favorites.NewStore(pool)
	profileStore := redisdb.NewProfileStore(rdb)

	accountsRepo := accounts.NewStore(pool)
	identitiesRepo := identities.NewStore(pool)
	authService, err := authorization.NewService(
		accountsRepo,
		identitiesRepo,
		sessions.NewStore(pool),
		credentialsint.NewTokenIssuer(cfg.JWTSecret, cfg.AccessTokenTTL),
		cfg.RefreshTokenTTL,
		log,
	)
	if err != nil {
		return err
	}
	mediaService := media.NewService(media.NewTMDBClient(cfg.TMDBAPIKey), rdb, log)
	eventService := events.NewService(embeddingsRepo, profileStore, redisdb.NewEventStream(rdb), log)
	feedService := feed.NewService(embeddingsRepo, eventsRepo, favoritesRepo, profileStore, redisdb.NewTrendingStore(rdb), mediaService, log)
	catalogService := catalog.NewService(embeddingsRepo, mediaService)
	profileService := profile.NewService(eventsRepo, favoritesRepo, mediaService)
	accountService := accounts.NewService(accountsRepo, identitiesRepo, profileStore, log)
	favoriteService := favorites.NewService(favoritesRepo, eventService, mediaService, log)

	go internal.Background(ctx)

	static, err := web.Static()
	if err != nil {
		return err
	}

	e := NewServer(Deps{
		Log:           log,
		Authenticator: authService,
		Authorization: authService,
		Accounts:      accountService,
		Feed:          feedService,
		Media:         mediaService,
		Favorites:     favoriteService,
		Events:        eventService,
		Catalog:       catalogService,
		Profile:       profileService,
		Static:        static,
		Readiness: []healthgt.Check{
			{Name: "postgres", Run: gormdb.Ping(pool)},
			{Name: "redis", Run: rdb.Check},
		},
	})

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           e,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Info("http server listening", slog.String("addr", cfg.HTTPAddr), slog.String("env", cfg.Env))
		if err := srv.ListenAndServe(); !stderrors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr)
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	log.Info("http server stopped")
	return nil
}
