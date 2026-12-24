package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"pasat/apps/api/internal/logging"
)

// RequestLogger logs one structured line per request and stores the
// request-scoped logger (including the request ID) in the request context.
func RequestLogger(logger *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			req := c.Request()
			requestID := c.Response().Header().Get(echo.HeaderXRequestID)
			// reqLogger already carries the request_id attribute.
			reqLogger := logging.WithRequestID(logger, requestID)
			c.SetRequest(req.WithContext(logging.ContextWithLogger(req.Context(), reqLogger)))

			err := next(c)

			// Echo renders returned errors through the HTTPErrorHandler after
			// this middleware unwinds, so the response status is adjusted here
			// from the error to keep logs truthful.
			status := c.Response().Status
			if err != nil {
				var he *echo.HTTPError
				switch {
				case errors.As(err, &he):
					status = he.Code
				case status == http.StatusOK:
					status = http.StatusInternalServerError
				}
			}

			attrs := []slog.Attr{
				slog.String("method", req.Method),
				slog.String("path", req.URL.Path),
				slog.Int("status", status),
				slog.Float64("latency_ms", float64(time.Since(start).Microseconds())/1000.0),
				slog.String("remote_ip", c.RealIP()),
			}
			if err != nil {
				attrs = append(attrs, slog.String("error", err.Error()))
			}

			level := slog.LevelInfo
			if status >= 500 {
				level = slog.LevelError
			} else if status >= 400 {
				level = slog.LevelWarn
			}
			reqLogger.LogAttrs(context.Background(), level, "request completed", attrs...)

			return err
		}
	}
}

// recoverConfig routes panics into the structured logger while letting Echo
// convert them into a 500 response through the HTTPErrorHandler.
// The returned error is passed back on purpose: when LogErrorFunc returns
// nil, Echo skips the centralized error handler and the panic is swallowed.
func recoverConfig() middleware.RecoverConfig {
	return middleware.RecoverConfig{
		StackSize: 4 << 10,
		LogErrorFunc: func(c echo.Context, err error, stack []byte) error {
			logging.FromContext(c.Request().Context()).ErrorContext(
				c.Request().Context(),
				"panic recovered",
				slog.String("error", err.Error()),
				slog.String("path", c.Request().URL.Path),
				slog.String("stack", string(stack)),
			)
			return err
		},
	}
}

// slogWriter adapts slog output for Echo's internal logger.
type slogWriter struct {
	logger *slog.Logger
}

func (w *slogWriter) Write(p []byte) (int, error) {
	w.logger.Info("echo", slog.String("message", string(p)))
	return len(p), nil
}

func (w *slogWriter) String() string { return fmt.Sprintf("%T", w) }
