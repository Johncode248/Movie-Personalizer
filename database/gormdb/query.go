package gormdb

import (
	stderrors "errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	databasepg "github.com/Johncode248/Movie-Personalizer/database/common"
	"github.com/Johncode248/Movie-Personalizer/library/errors"
)

func filter(db *gorm.DB, q databasepg.Query) *gorm.DB {
	if len(q.Where) > 0 {
		db = db.Where(q.Where)
	}
	if len(q.Not) > 0 {
		db = db.Not(q.Not)
	}
	return db
}

func shape(db *gorm.DB, q databasepg.Query) *gorm.DB {
	db = filter(db, q)
	if len(q.Columns) > 0 {
		db = db.Select(q.Columns)
	}
	if q.Distinct {
		db = db.Distinct()
	}
	for _, o := range q.OrderBy {
		if o.Direction == databasepg.DirectionUnknown {
			continue
		}
		db = db.Order(clause.OrderByColumn{Column: clause.Column{Name: o.Column}, Desc: o.Direction == databasepg.DirectionDescending})
	}
	if q.Random {
		db = db.Clauses(clause.OrderBy{Expression: clause.Expr{SQL: "random()"}})
	}
	if q.Limit > 0 {
		db = db.Limit(q.Limit)
	}
	if q.Offset > 0 {
		db = db.Offset(q.Offset)
	}
	return db
}

func translate(err error) error {
	switch {
	case err == nil:
		return nil
	case stderrors.Is(err, gorm.ErrDuplicatedKey):
		return errors.Conflict
	case stderrors.Is(err, gorm.ErrForeignKeyViolated):
		return errors.NotFound
	case stderrors.Is(err, gorm.ErrRecordNotFound):
		return errors.NotFound
	}
	return err
}
