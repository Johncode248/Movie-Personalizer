package accountspg

import (
	identitiespg "github.com/Johncode248/Movie-Personalizer/project/common/identities"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type DeleteTransaction struct {
	Account  *Account
	Identity *identitiespg.Identity
	Vector   *[]float32
	Seen     *[]mediapg.ItemRef
}

func NewDeleteTransaction() *DeleteTransaction {
	return &DeleteTransaction{
		Account:  &Account{},
		Identity: &identitiespg.Identity{},
		Vector:   new([]float32),
		Seen:     new([]mediapg.ItemRef),
	}
}
