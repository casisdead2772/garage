package garage

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

func (h *Handler) CreateFuelEntry(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle id")
	}
	input, err := decodeFuelEntryInput(c, h.location)
	if err != nil {
		return err
	}
	principal := auth.PrincipalFromContext(c)
	entry, err := h.fuel.create(c.Request().Context(), principal.UserID, c.Param("id"), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, entry)
}

func (h *Handler) UpdateFuelEntry(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid fuel entry id")
	}
	input, err := decodeFuelEntryInput(c, h.location)
	if err != nil {
		return err
	}
	principal := auth.PrincipalFromContext(c)
	entry, err := h.fuel.update(c.Request().Context(), principal.UserID, c.Param("id"), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, entry)
}

func decodeFuelEntryInput(c echo.Context, location *time.Location) (fuelEntryInput, error) {
	var input fuelEntryInput
	if err := request.JSON(c, &input); err != nil {
		return input, err
	}
	if err := input.validate(location); err != nil {
		return input, err
	}
	return input, nil
}
