package garage

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

func (h *Handler) List(c echo.Context) error {
	principal := auth.PrincipalFromContext(c)
	items, totalCost, err := h.vehicles.list(c.Request().Context(), principal.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items, "total_cost_minor": totalCost, "currency": h.currency})
}

func (h *Handler) CreateVehicle(c echo.Context) error {
	var input vehicleInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if err := input.validate(); err != nil {
		return err
	}
	principal := auth.PrincipalFromContext(c)
	vehicle, err := h.vehicles.create(c.Request().Context(), principal.UserID, input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, vehicle)
}

func (h *Handler) GetVehicle(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle id")
	}
	principal := auth.PrincipalFromContext(c)
	detail, err := h.vehicles.get(c.Request().Context(), principal.UserID, c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, detail)
}

func (h *Handler) UpdateVehicle(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle id")
	}
	var input vehicleInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if err := input.validate(); err != nil {
		return err
	}
	principal := auth.PrincipalFromContext(c)
	vehicle, err := h.vehicles.update(c.Request().Context(), principal.UserID, c.Param("id"), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, vehicle)
}
