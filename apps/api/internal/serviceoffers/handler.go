package serviceoffers

import (
	"context"
	"net/http"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type Handler struct {
	pool     *pgxpool.Pool
	currency string
}

func NewHandler(pool *pgxpool.Pool, currency string) *Handler {
	return &Handler{pool: pool, currency: currency}
}

func (h *Handler) service() *Service {
	return NewService(h.pool)
}

func (h *Handler) Register(e *echo.Echo, requireAuth echo.MiddlewareFunc) {
	e.GET("/api/v1/service/points/:id/services", h.ListOffers, requireAuth)
	e.POST("/api/v1/service/points/:id/services", h.CreateOffer, requireAuth)
	e.PUT("/api/v1/service/points/:id/services/:service_id", h.ReplaceOffer, requireAuth)
	h.registerAdmin(e, requireAuth)
}

func (h *Handler) ListOffers(c echo.Context) error {
	if !validPointID(c.Param("id")) {
		return badRequest("Invalid auto service point id")
	}
	principal := auth.PrincipalFromContext(c)
	items, err := h.service().ListOffers(c.Request().Context(), principal.UserID, c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) CreateOffer(c echo.Context) error {
	return h.create(c, h.service().CreateOffer)
}

func (h *Handler) create(c echo.Context, save func(context.Context, string, string, OfferInput) (Offer, error)) error {
	if !validPointID(c.Param("id")) {
		return badRequest("Invalid auto service point id")
	}
	var input OfferInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if err := input.normalize(h.currency); err != nil {
		return err
	}
	principal := auth.PrincipalFromContext(c)
	offer, err := save(c.Request().Context(), principal.UserID, c.Param("id"), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, offer)
}

func (h *Handler) ReplaceOffer(c echo.Context) error {
	return h.replace(c, h.service().ReplaceOffer)
}

func (h *Handler) replace(
	c echo.Context,
	save func(context.Context, string, string, string, OfferInput, time.Time) (Offer, error),
) error {
	if !validPointID(c.Param("id")) || !uuidPattern.MatchString(c.Param("service_id")) {
		return badRequest("Invalid auto service point or service id")
	}
	var input replaceOfferInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if err := input.OfferInput.normalize(h.currency); err != nil {
		return err
	}
	if input.UpdatedAt.IsZero() {
		return badRequest("updated_at is required")
	}
	principal := auth.PrincipalFromContext(c)
	offer, err := save(
		c.Request().Context(), principal.UserID, c.Param("id"), c.Param("service_id"),
		input.OfferInput, input.UpdatedAt,
	)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, offer)
}

func validPointID(value string) bool {
	return uuidPattern.MatchString(value)
}
