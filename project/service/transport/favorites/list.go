package favoritesgt

import (
	"net/http"

	"github.com/labstack/echo/v4"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/credentials"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/request"
)

func (h *Handler) List(c echo.Context) error {
	limit, err := request.QueryInt(c, "limit", 50, 1, 100)
	if err != nil {
		return err
	}
	offset, err := request.QueryInt(c, "offset", 0, 0, 100_000)
	if err != nil {
		return err
	}
	items, err := h.svc.List(c.Request().Context(), credentials.AccountId(c), limit, offset)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, mediapg.NewListResponse(items))
}
