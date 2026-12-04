package gormdb

import (
	"context"
	"strconv"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	databasepg "github.com/Johncode248/Movie-Personalizer/database/common"
)

func Search[T any](ctx context.Context, db *gorm.DB, s databasepg.Search) ([]T, error) {
	var out []T
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if s.Nearest.EfSearch > 0 {
			if err := tx.Exec("SELECT set_config('hnsw.ef_search', ?, true)", strconv.Itoa(s.Nearest.EfSearch)).Error; err != nil {
				return err
			}
		}
		q := shape(tx.Model(new(T)), s.Query).Clauses(clause.OrderBy{Expression: clause.Expr{
			SQL:  "? <=> ?",
			Vars: []any{clause.Column{Name: s.Nearest.Column}, s.Nearest.Vector},
		}})
		return q.Find(&out).Error
	})
	return out, translate(err)
}
