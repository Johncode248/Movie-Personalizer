package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Johncode248/Movie-Personalizer/database"
	"github.com/Johncode248/Movie-Personalizer/database/gormdb"
	"github.com/Johncode248/Movie-Personalizer/variables"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := variables.Load()
	if err != nil {
		return err
	}
	if err := cfg.ForMigrate(); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := gormdb.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer gormdb.Close(db)
	if err := database.Migrate(ctx, db); err != nil {
		return err
	}
	slog.Info("migrations applied")
	return nil
}
