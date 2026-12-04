package gormdb

import (
	"context"

	"gorm.io/gorm"

	databasepg "github.com/Johncode248/Movie-Personalizer/database/common"
)

func Select[T any](ctx context.Context, db *gorm.DB, q databasepg.Query) ([]T, error) {
	var out []T
	err := shape(db.WithContext(ctx).Model(new(T)), q).Find(&out).Error
	return out, translate(err)
}

func First[T any](ctx context.Context, db *gorm.DB, q databasepg.Query) (T, error) {
	var out T
	err := shape(db.WithContext(ctx).Model(&out), q).Take(&out).Error
	return out, translate(err)
}

func Count[T any](ctx context.Context, db *gorm.DB, q databasepg.Query) (int, error) {
	var n int64
	err := filter(db.WithContext(ctx).Model(new(T)), q).Count(&n).Error
	return int(n), translate(err)
}
