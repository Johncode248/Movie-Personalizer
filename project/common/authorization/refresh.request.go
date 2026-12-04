package authorizationpg

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required,max=256"`
}
