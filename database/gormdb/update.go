package gormdb

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	databasepg "github.com/Johncode248/Movie-Personalizer/database/common"
	"github.com/Johncode248/Movie-Personalizer/library/errors"
)

func Update[T any](ctx context.Context, db *gorm.DB, q databasepg.Query, set map[string]any) (int64, error) {
	if len(q.Where) == 0 {
		return 0, fmt.Errorf("%w: update requires a condition", errors.InvalidInput)
	}
	res := filter(db.WithContext(ctx).Model(new(T)), q).Updates(set)
	return res.RowsAffected, translate(res.Error)
}
