package accountspg

type DeleteRequest struct {
	Password string `json:"password" validate:"required,maxbytes=72"`
}
