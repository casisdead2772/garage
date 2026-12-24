package garage

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

func (h *Handler) CreateEntry(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle id")
	}
	input, err := decodeEntryInput(c, h.location)
	if err != nil {
		return err
	}
	principal := auth.PrincipalFromContext(c)
	entry, err := h.entries.create(c.Request().Context(), principal.UserID, c.Param("id"), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, entry)
}

func (h *Handler) UpdateEntry(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid entry id")
	}
	input, err := decodeEntryInput(c, h.location)
	if err != nil {
		return err
	}
	principal := auth.PrincipalFromContext(c)
	entry, err := h.entries.update(c.Request().Context(), principal.UserID, c.Param("id"), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, entry)
}

func decodeEntryInput(c echo.Context, location *time.Location) (maintenanceEntryInput, error) {
	var input maintenanceEntryInput
	if err := request.JSON(c, &input); err != nil {
		return input, err
	}
	if err := input.validate(location); err != nil {
		return input, err
	}
	return input, nil
}
