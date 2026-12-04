package favoritesgt

import (
	"net/http"

	"github.com/labstack/echo/v4"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/credentials"
)

func (h *Handler) Ids(c echo.Context) error {
	refs, err := h.svc.Refs(c.Request().Context(), credentials.AccountId(c))
	if err != nil {
		return err
	}
	if refs == nil {
		refs = []mediapg.ItemRef{}
	}
	return c.JSON(http.StatusOK, map[string]any{"items": refs})
}
