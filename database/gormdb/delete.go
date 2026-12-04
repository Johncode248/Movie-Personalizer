package gormdb

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	databasepg "github.com/Johncode248/Movie-Personalizer/database/common"
	"github.com/Johncode248/Movie-Personalizer/library/errors"
)

func Delete[T any](ctx context.Context, db *gorm.DB, q databasepg.Query) (int64, error) {
	if len(q.Where) == 0 {
		return 0, fmt.Errorf("%w: delete requires a condition", errors.InvalidInput)
	}
	res := filter(db.WithContext(ctx), q).Delete(new(T))
	return res.RowsAffected, translate(res.Error)
}
