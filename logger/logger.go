package logger

import (
	"log/slog"
	"os"
	"strings"
)

const production = "production"

var levels = map[string]slog.Level{
	"debug": slog.LevelDebug,
	"info":  slog.LevelInfo,
	"warn":  slog.LevelWarn,
	"error": slog.LevelError,
}

func New(env, level string) *slog.Logger {
	opts := &slog.HandlerOptions{Level: levels[strings.ToLower(level)]}
	if env == production {
		return slog.New(slog.NewJSONHandler(os.Stdout, opts))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, opts))
}
