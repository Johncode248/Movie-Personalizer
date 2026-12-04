package authorizationgt

import (
	"net/http"

	"github.com/labstack/echo/v4"

	authorizationpg "github.com/Johncode248/Movie-Personalizer/project/common/authorization"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/request"
)

func (h *Handler) Refresh(c echo.Context) error {
	var req authorizationpg.RefreshRequest
	if err := request.Bind(c, &req); err != nil {
		return err
	}
	session, err := h.svc.Refresh(c.Request().Context(), req.RefreshToken)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, session)
}
