package gormdb

import (
	"context"

	"gorm.io/gorm"
)

func Create(ctx context.Context, db *gorm.DB, value any) error {
	return translate(db.WithContext(ctx).Create(value).Error)
}
