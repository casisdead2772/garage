// Package health implements the liveness and readiness probes.
//
// The handlers intentionally return a fixed, contract-shaped payload and
// never expose connection errors, DSN details or any other internals.
package health

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

// readyTimeout bounds the database ping so a stuck pool cannot hang probes.
const readyTimeout = 2 * time.Second

// Handler serves the process health endpoints.
type Handler struct {
	pool *pgxpool.Pool
}

// NewHandler builds the health handler on top of the connection pool.
func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{pool: pool}
}

// Register mounts the health routes on the root of the router.
func (h *Handler) Register(e *echo.Echo) {
	e.GET("/health/live", h.Live)
	e.GET("/health/ready", h.Ready)
}

// Live reports that the process is running. It performs no dependency checks.
func (h *Handler) Live(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// Ready reports whether the API can serve traffic, i.e. the database is
// reachable. The response body is part of the operational contract.
func (h *Handler) Ready(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), readyTimeout)
	defer cancel()

	if err := h.pool.Ping(ctx); err != nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{
			"status":   "unavailable",
			"database": "down",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"status":   "ok",
		"database": "up",
	})
}
