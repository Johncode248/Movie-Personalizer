package credentials

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
)

const accountIdKey = "account_id"

type Authenticator interface {
	Authenticate(ctx context.Context, accessToken string) (uuid.UUID, error)
}

func AccountId(c echo.Context) uuid.UUID {
	id, _ := c.Get(accountIdKey).(uuid.UUID)
	return id
}

func RequireAuth(a Authenticator) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			header := c.Request().Header.Get(echo.HeaderAuthorization)
			scheme, token, ok := strings.Cut(header, " ")
			if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
				return errors.Unauthorized
			}
			id, err := a.Authenticate(c.Request().Context(), strings.TrimSpace(token))
			if err != nil {
				return err
			}
			c.Set(accountIdKey, id)
			return next(c)
		}
	}
}
