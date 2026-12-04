package favoritespg

import mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"

type CreateTransaction struct {
	Media    *mediapg.Media
	Favorite *Favorite
}

func NewCreateTransaction() *CreateTransaction {
	return &CreateTransaction{Media: &mediapg.Media{}, Favorite: &Favorite{}}
}
