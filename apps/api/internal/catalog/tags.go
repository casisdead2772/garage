package catalog

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// TODO: Restore moderation filtering after the skeleton stage; all tag links are currently public.
func (h *Handler) ListSpecializationTags(c echo.Context) error {
	items, err := h.service.ListSpecializationTags(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, TagListResponse{Items: items})
}

// TODO: Restore moderation filtering after the skeleton stage; all tag links are currently public.
func (h *Handler) ListVehicleMakes(c echo.Context) error {
	items, err := h.service.ListVehicleMakes(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, TagListResponse{Items: items})
}
