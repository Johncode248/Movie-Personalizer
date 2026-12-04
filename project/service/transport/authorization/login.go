package authorizationgt

import (
	"net/http"

	"github.com/labstack/echo/v4"

	authorizationpg "github.com/Johncode248/Movie-Personalizer/project/common/authorization"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/request"
)

func (h *Handler) Login(c echo.Context) error {
	var req authorizationpg.LoginRequest
	if err := request.Bind(c, &req); err != nil {
		return err
	}
	session, err := h.svc.Login(c.Request().Context(), req.Email, req.Password)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, session)
}
