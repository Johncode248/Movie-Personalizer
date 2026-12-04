package feedgt

import (
	"net/http"

	"github.com/labstack/echo/v4"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/feed"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/request"
)

func (h *Handler) Trending(c echo.Context) error {
	limit, err := request.QueryInt(c, "limit", feed.DefaultLimit, 1, feed.MaxLimit)
	if err != nil {
		return err
	}
	items, err := h.svc.Trending(c.Request().Context(), limit)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, mediapg.NewListResponse(items))
}
