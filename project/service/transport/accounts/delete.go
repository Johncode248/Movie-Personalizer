package accountsgt

import (
	"net/http"

	"github.com/labstack/echo/v4"

	accountspg "github.com/Johncode248/Movie-Personalizer/project/common/accounts"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/credentials"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/request"
)

func (h *Handler) Delete(c echo.Context) error {
	var req accountspg.DeleteRequest
	if err := request.Bind(c, &req); err != nil {
		return err
	}
	if err := h.svc.Delete(c.Request().Context(), credentials.AccountId(c), req.Password); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}
