package httpserver

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/logging"
)

// ErrorResponse is the single error envelope returned by the API.
// Internal details are never exposed: the client receives a safe message,
// and the full error is written to the structured log with the request ID.
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// ErrorBody describes one API error.
type ErrorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}

// ErrorHandler returns Echo's unified HTTP error handler.
func ErrorHandler(logger *slog.Logger) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}

		status, code, message := classify(err)

		requestID := c.Response().Header().Get(echo.HeaderXRequestID)
		reqLogger := logging.WithRequestID(logger, requestID)
		if status >= http.StatusInternalServerError {
			reqLogger.Error("request failed",
				slog.String("method", c.Request().Method),
				slog.String("path", c.Request().URL.Path),
				slog.Int("status", status),
				slog.String("error", err.Error()),
			)
		}

		resp := ErrorResponse{Error: ErrorBody{
			Code:      code,
			Message:   message,
			RequestID: requestID,
		}}
		if writeErr := c.JSON(status, resp); writeErr != nil {
			reqLogger.Error("failed to write error response", slog.String("error", writeErr.Error()))
		}
	}
}

// classify maps an error to an HTTP status, a machine-readable code and a
// client-safe message. Unknown errors become 500 without any detail.
func classify(err error) (status int, code, message string) {
	var he *echo.HTTPError
	if errors.As(err, &he) {
		status = he.Code
		if msg, ok := he.Message.(string); ok && msg != "" {
			message = msg
		} else if he.Internal != nil {
			// Surface the internal echo error message for 4xx responses only.
			if he.Code < http.StatusInternalServerError {
				message = http.StatusText(he.Code)
			}
		}
		if message == "" {
			message = http.StatusText(he.Code)
		}
		if he.Code >= http.StatusInternalServerError {
			// Never leak framework internals for server-side failures.
			message = http.StatusText(he.Code)
		}
		return he.Code, echoErrorCode(he.Code), message
	}
	return http.StatusInternalServerError, "internal_error", http.StatusText(http.StatusInternalServerError)
}

// echoErrorCode derives a stable machine code from an HTTP status.
func echoErrorCode(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "bad_request"
	case http.StatusUnauthorized:
		return "unauthorized"
	case http.StatusForbidden:
		return "forbidden"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusMethodNotAllowed:
		return "method_not_allowed"
	case http.StatusConflict:
		return "conflict"
	case http.StatusRequestEntityTooLarge:
		return "payload_too_large"
	case http.StatusTooManyRequests:
		return "too_many_requests"
	default:
		if status >= http.StatusInternalServerError {
			return "internal_error"
		}
		return "request_error"
	}
}
