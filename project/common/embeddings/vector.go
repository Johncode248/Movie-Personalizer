package embeddingspg

import (
	"database/sql/driver"

	"github.com/pgvector/pgvector-go"
)

type Vector []float32

func (v Vector) Value() (driver.Value, error) {
	return pgvector.NewVector(v).Value()
}

func (v *Vector) Scan(src any) error {
	var parsed pgvector.Vector
	if err := parsed.Scan(src); err != nil {
		return err
	}
	*v = parsed.Slice()
	return nil
}
