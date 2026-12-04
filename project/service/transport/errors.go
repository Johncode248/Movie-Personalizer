package transport

import (
	stderrors "errors"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
)

type errorBody struct {
	Error errorPayload `json:"error"`
}

type errorPayload struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func newErrorHandler(log *slog.Logger) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}
		status, payload := mapError(err)
		if status >= http.StatusInternalServerError {
			log.Error("request failed",
				slog.String("request_id", requestId(c)),
				slog.String("path", c.Request().URL.Path),
				slog.Any("error", err))
		}
		if c.Request().Method == http.MethodHead {
			_ = c.NoContent(status)
			return
		}
		if err := c.JSON(status, errorBody{Error: payload}); err != nil {
			log.Error("write error response failed", slog.Any("error", err))
		}
	}
}

func mapError(err error) (int, errorPayload) {
	var (
		verr *ValidationError
		herr *echo.HTTPError
	)
	switch {
	case stderrors.As(err, &verr):
		return http.StatusUnprocessableEntity, errorPayload{Code: "validation_failed", Message: "request validation failed", Fields: verr.Fields}
	case stderrors.Is(err, errors.InvalidCredentials):
		return http.StatusUnauthorized, errorPayload{Code: "invalid_credentials", Message: "invalid email or password"}
	case stderrors.Is(err, errors.Unauthorized):
		return http.StatusUnauthorized, errorPayload{Code: "unauthorized", Message: "authentication required"}
	case stderrors.Is(err, errors.NotFound):
		return http.StatusNotFound, errorPayload{Code: "not_found", Message: "resource not found"}
	case stderrors.Is(err, errors.Conflict):
		return http.StatusConflict, errorPayload{Code: "conflict", Message: "resource already exists"}
	case stderrors.Is(err, errors.InvalidInput):
		return http.StatusBadRequest, errorPayload{Code: "invalid_input", Message: err.Error()}
	case stderrors.As(err, &herr):
		return herr.Code, errorPayload{Code: httpCode(herr.Code), Message: httpMessage(herr)}
	}
	return http.StatusInternalServerError, errorPayload{Code: "internal_error", Message: "internal server error"}
}

func httpCode(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "bad_request"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusMethodNotAllowed:
		return "method_not_allowed"
	case http.StatusRequestEntityTooLarge:
		return "payload_too_large"
	case http.StatusTooManyRequests:
		return "rate_limited"
	}
	return "http_error"
}

func httpMessage(herr *echo.HTTPError) string {
	if herr.Code == http.StatusBadRequest {
		return "malformed request"
	}
	if msg, ok := herr.Message.(string); ok {
		return msg
	}
	return http.StatusText(herr.Code)
}
