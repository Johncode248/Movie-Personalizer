package internal

import (
	"context"

	"gorm.io/gorm"

	"github.com/Johncode248/Movie-Personalizer/database"
)

func Migrate(ctx context.Context, db *gorm.DB) error {
	return database.Migrate(ctx, db)
}

func Background(ctx context.Context) {
}
