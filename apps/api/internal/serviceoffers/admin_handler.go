package serviceoffers

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
)

// Administrators edit the price list of any card, with or without an owner.
// price_updated_by keeps who changed a price.
func (h *Handler) registerAdmin(e *echo.Echo, requireAuth echo.MiddlewareFunc) {
	admin := []echo.MiddlewareFunc{requireAuth, auth.RequireRoles("admin")}
	e.GET("/api/v1/admin/service-points/:id/services", h.AdminListOffers, admin...)
	e.POST("/api/v1/admin/service-points/:id/services", h.AdminCreateOffer, admin...)
	e.PUT("/api/v1/admin/service-points/:id/services/:service_id", h.AdminReplaceOffer, admin...)
}

func (h *Handler) AdminListOffers(c echo.Context) error {
	if !validPointID(c.Param("id")) {
		return badRequest("Invalid auto service point id")
	}
	items, err := h.service().store.ListOffers(c.Request().Context(), h.pool, c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) AdminCreateOffer(c echo.Context) error {
	return h.create(c, h.service().AdminCreateOffer)
}

func (h *Handler) AdminReplaceOffer(c echo.Context) error {
	return h.replace(c, h.service().AdminReplaceOffer)
}

func (s *Service) asAdmin(pointID string) lockPoint {
	return func(ctx context.Context, tx pgx.Tx) error { return s.store.LockPoint(ctx, tx, pointID) }
}

func (s *Service) AdminCreateOffer(ctx context.Context, userID, pointID string, input OfferInput) (Offer, error) {
	return s.createOffer(ctx, s.asAdmin(pointID), userID, pointID, input)
}

func (s *Service) AdminReplaceOffer(
	ctx context.Context,
	userID, pointID, offerID string,
	input OfferInput,
	expectedUpdatedAt time.Time,
) (Offer, error) {
	return s.replaceOffer(ctx, s.asAdmin(pointID), userID, pointID, offerID, input, expectedUpdatedAt)
}
