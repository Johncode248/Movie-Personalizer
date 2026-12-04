package authorizationgt

import (
	"context"

	authorizationpg "github.com/Johncode248/Movie-Personalizer/project/common/authorization"
)

type Service interface {
	Register(ctx context.Context, email, password, name string) (authorizationpg.SessionResponse, error)
	Login(ctx context.Context, email, password string) (authorizationpg.SessionResponse, error)
	Refresh(ctx context.Context, refreshToken string) (authorizationpg.SessionResponse, error)
	Logout(ctx context.Context, refreshToken string) error
}

type Handler struct {
	svc Service
}

func New(svc Service) *Handler {
	return &Handler{svc: svc}
}
