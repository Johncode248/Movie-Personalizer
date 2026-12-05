package databasepg

import "database/sql/driver"

type Direction int

const (
	DirectionUnknown Direction = iota
	DirectionAscending
	DirectionDescending
)

type Order struct {
	Column    string
	Direction Direction
}

type Nearest struct {
	Column     string
	Vector     driver.Valuer
	EfSearch   int
	Similarity string
}

type Search struct {
	Query   Query
	Nearest Nearest
}

type Query struct {
	Columns  []string
	Distinct bool
	Where    map[string]any
	Not      map[string]any
	OrderBy  []Order
	Limit    int
	Offset   int
}
