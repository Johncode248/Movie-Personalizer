package favoritespg

type DeleteTransaction struct {
	Favorite *Favorite
}

func NewDeleteTransaction() *DeleteTransaction {
	return &DeleteTransaction{Favorite: &Favorite{}}
}
