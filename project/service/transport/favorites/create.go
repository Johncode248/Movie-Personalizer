package favoritesgt

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/Johncode248/Movie-Personalizer/project/service/transport/credentials"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/request"
)

func (h *Handler) Create(c echo.Context) error {
	ref, err := request.ItemRefFromPath(c)
	if err != nil {
		return err
	}
	if err := h.svc.Create(c.Request().Context(), credentials.AccountId(c), ref); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}
