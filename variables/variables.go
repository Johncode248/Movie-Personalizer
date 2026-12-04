package variables

import (
	stderrors "errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	Env             string        `env:"APP_ENV" envDefault:"development"`
	HTTPAddr        string        `env:"HTTP_ADDR" envDefault:":8080"`
	LogLevel        string        `env:"LOG_LEVEL" envDefault:"info"`
	DatabaseURL     string        `env:"DATABASE_URL"`
	RedisAddr       string        `env:"REDIS_ADDR" envDefault:"localhost:6379"`
	RedisPassword   string        `env:"REDIS_PASSWORD"`
	RedisDB         int           `env:"REDIS_DB" envDefault:"0"`
	JWTSecret       string        `env:"JWT_SECRET"`
	AccessTokenTTL  time.Duration `env:"ACCESS_TOKEN_TTL" envDefault:"24h"`
	RefreshTokenTTL time.Duration `env:"REFRESH_TOKEN_TTL" envDefault:"720h"`
	TMDBAPIKey      string        `env:"TMDB_API_KEY"`
	OllamaURL       string        `env:"OLLAMA_URL" envDefault:"http://localhost:11434"`
	EmbeddingModel  string        `env:"EMBEDDING_MODEL" envDefault:"nomic-embed-text"`
	EmbeddingPrefix string        `env:"EMBEDDING_DOC_PREFIX" envDefault:"search_document: "`
}

const minJWTSecretLength = 32

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !stderrors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse environment: %w", err)
	}
	return cfg, nil
}

func (c Config) ForAPI() error {
	return check(
		required("DATABASE_URL", c.DatabaseURL),
		required("REDIS_ADDR", c.RedisAddr),
		required("TMDB_API_KEY", c.TMDBAPIKey),
		c.jwtSecret(),
	)
}

func (c Config) ForWorker() error {
	return check(
		required("DATABASE_URL", c.DatabaseURL),
		required("REDIS_ADDR", c.RedisAddr),
	)
}

func (c Config) ForIngest() error {
	return check(
		required("DATABASE_URL", c.DatabaseURL),
		required("TMDB_API_KEY", c.TMDBAPIKey),
		required("OLLAMA_URL", c.OllamaURL),
		required("EMBEDDING_MODEL", c.EmbeddingModel),
	)
}

func (c Config) ForMigrate() error {
	return check(required("DATABASE_URL", c.DatabaseURL))
}

func (c Config) jwtSecret() error {
	if len(c.JWTSecret) < minJWTSecretLength {
		return fmt.Errorf("JWT_SECRET must be at least %d characters", minJWTSecretLength)
	}
	return nil
}

func required(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", name)
	}
	return nil
}

func check(errs ...error) error {
	return stderrors.Join(errs...)
}
