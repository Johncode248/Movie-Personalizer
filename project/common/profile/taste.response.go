package profilepg

type GenreScore struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type TasteResponse struct {
	Likes   int          `json:"likes"`
	Hidden  int          `json:"hidden"`
	Liked   []GenreScore `json:"liked_genres"`
	Avoided []GenreScore `json:"avoided_genres"`
}
