package database

import (
	"context"
	_ "embed"
	"fmt"

	"gorm.io/gorm"
)

//go:embed migrations.txt
var migrations string

func Migrate(ctx context.Context, db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	if _, err := sqlDB.ExecContext(ctx, migrations); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}
