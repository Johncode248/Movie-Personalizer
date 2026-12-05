package gormdb

import (
	"context"
	"fmt"
	"strconv"
	"strings"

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
		query := s.Query
		columns := strings.Join(query.Columns, ", ")
		if s.Nearest.Similarity != "" {
			query.Columns = nil
		}
		q := shape(tx.Model(new(T)), query)
		if s.Nearest.Similarity != "" {
			if columns == "" {
				columns = "*"
			}
			q = q.Select(fmt.Sprintf("%s, 1 - (%s <=> ?) AS %s", columns, s.Nearest.Column, s.Nearest.Similarity), s.Nearest.Vector)
		}
		q = q.Clauses(clause.OrderBy{Expression: clause.Expr{
			SQL:  "? <=> ?",
			Vars: []any{clause.Column{Name: s.Nearest.Column}, s.Nearest.Vector},
		}})
		return q.Find(&out).Error
	})
	return out, translate(err)
}
