package feedgt

import (
	"net/http"

	"github.com/labstack/echo/v4"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/feed"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/credentials"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/request"
)

func (h *Handler) Feed(c echo.Context) error {
	limit, err := request.QueryInt(c, "limit", feed.DefaultLimit, 1, feed.MaxLimit)
	if err != nil {
		return err
	}
	items, err := h.svc.Feed(c.Request().Context(), credentials.AccountId(c), limit)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, mediapg.NewRecommendationResponse(items))
}
