package eventspg

type CreateRequest struct {
	TMDBId    int    `json:"tmdb_id" validate:"required,gt=0"`
	MediaType string `json:"media_type" validate:"required,oneof=movie tv"`
	Type      string `json:"type" validate:"required,oneof=view like dislike"`
}
