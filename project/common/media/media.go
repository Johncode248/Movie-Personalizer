package mediapg

type Genre struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type Media struct {
	Id          int       `json:"id"`
	MediaType   MediaType `json:"media_type"`
	Title       string    `json:"title"`
	Tagline     string    `json:"tagline,omitempty"`
	Overview    string    `json:"overview"`
	PosterURL   string    `json:"poster_url,omitempty"`
	BackdropURL string    `json:"backdrop_url,omitempty"`
	ReleaseDate string    `json:"release_date,omitempty"`
	Genres      []Genre   `json:"genres"`
	VoteAverage float64   `json:"vote_average"`
	Keywords    []string  `json:"-"`
}

func (m Media) Ref() ItemRef {
	return ItemRef{TMDBId: m.Id, MediaType: m.MediaType}
}
