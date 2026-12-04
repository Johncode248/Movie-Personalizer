package eventsgt

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	eventspg "github.com/Johncode248/Movie-Personalizer/project/common/events"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/credentials"
	"github.com/Johncode248/Movie-Personalizer/project/service/transport/request"
)

type Service interface {
	Record(ctx context.Context, accountId uuid.UUID, ref mediapg.ItemRef, typ eventspg.EventType) error
}

type Handler struct {
	svc Service
}

func New(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Create(c echo.Context) error {
	var req eventspg.CreateRequest
	if err := request.Bind(c, &req); err != nil {
		return err
	}
	ref := mediapg.ItemRef{TMDBId: req.TMDBId, MediaType: mediapg.MediaType(req.MediaType)}
	if err := h.svc.Record(c.Request().Context(), credentials.AccountId(c), ref, eventspg.EventType(req.Type)); err != nil {
		return err
	}
	return c.NoContent(http.StatusAccepted)
}
