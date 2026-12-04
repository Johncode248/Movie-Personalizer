package accountsgt

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	accountspg "github.com/Johncode248/Movie-Personalizer/project/common/accounts"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/credentials"
)

type Service interface {
	Get(ctx context.Context, id uuid.UUID) (accountspg.Account, error)
	Delete(ctx context.Context, id uuid.UUID, password string) error
}

type Handler struct {
	svc Service
}

func New(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Get(c echo.Context) error {
	account, err := h.svc.Get(c.Request().Context(), credentials.AccountId(c))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, account)
}
