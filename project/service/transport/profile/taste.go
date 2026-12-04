package profilegt

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/Johncode248/Movie-Personalizer/project/service/transport/credentials"
)

func (h *Handler) Taste(c echo.Context) error {
	response, err := h.svc.Taste(c.Request().Context(), credentials.AccountId(c))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response)
}
