package mediagt

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/Johncode248/Movie-Personalizer/project/service/transport/request"
)

func (h *Handler) Details(c echo.Context) error {
	ref, err := request.ItemRefFromPath(c)
	if err != nil {
		return err
	}
	media, err := h.svc.Get(c.Request().Context(), ref)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, media)
}
