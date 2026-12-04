package feedgt

import (
	"net/http"

	"github.com/labstack/echo/v4"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/feed"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/request"
)

const defaultSimilarLimit = 12

func (h *Handler) Similar(c echo.Context) error {
	ref, err := request.ItemRefFromPath(c)
	if err != nil {
		return err
	}
	limit, err := request.QueryInt(c, "limit", defaultSimilarLimit, 1, feed.MaxLimit)
	if err != nil {
		return err
	}
	items, err := h.svc.Similar(c.Request().Context(), ref, limit)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, mediapg.NewListResponse(items))
}
