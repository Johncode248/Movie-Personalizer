package healthgt

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

const checkTimeout = 3 * time.Second

type Check struct {
	Name string
	Run  func(ctx context.Context) error
}

type Handler struct {
	log    *slog.Logger
	checks []Check
}

func New(log *slog.Logger, checks []Check) *Handler {
	return &Handler{log: log, checks: checks}
}

func (h *Handler) Live(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Ready(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), checkTimeout)
	defer cancel()

	status := http.StatusOK
	results := make(map[string]string, len(h.checks))
	for _, check := range h.checks {
		if err := check.Run(ctx); err != nil {
			h.log.Warn("readiness check failed", slog.String("check", check.Name), slog.Any("error", err))
			results[check.Name] = "unavailable"
			status = http.StatusServiceUnavailable
			continue
		}
		results[check.Name] = "ok"
	}
	return c.JSON(status, results)
}
