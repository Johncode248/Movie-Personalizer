package cataloggt

import (
	"net/http"

	"github.com/labstack/echo/v4"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/request"
)

func (h *Handler) List(c echo.Context) error {
	var mediaType mediapg.MediaType
	if raw := c.QueryParam("type"); raw != "" {
		parsed, err := mediapg.ParseMediaType(raw)
		if err != nil {
			return err
		}
		mediaType = parsed
	}
	page, err := request.QueryInt(c, "page", 1, 1, 100_000)
	if err != nil {
		return err
	}
	limit, err := request.QueryInt(c, "limit", 24, 1, 60)
	if err != nil {
		return err
	}
	response, err := h.svc.List(c.Request().Context(), mediaType, page, limit)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response)
}
