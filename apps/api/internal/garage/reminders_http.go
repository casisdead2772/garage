package garage

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

func (h *Handler) CreateReminder(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle id")
	}
	input, err := decodeReminderInput(c)
	if err != nil {
		return err
	}
	if input.NextDueDate == nil && input.NextDueOdometerKm == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "At least one due date or odometer is required")
	}
	principal := auth.PrincipalFromContext(c)
	reminder, err := h.reminders.create(c.Request().Context(), principal.UserID, c.Param("id"), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, reminder)
}

func (h *Handler) UpdateReminder(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid reminder id")
	}
	input, err := decodeReminderInput(c)
	if err != nil {
		return err
	}
	principal := auth.PrincipalFromContext(c)
	reminder, err := h.reminders.update(c.Request().Context(), principal.UserID, c.Param("id"), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, reminder)
}

func decodeReminderInput(c echo.Context) (maintenanceReminderInput, error) {
	var input maintenanceReminderInput
	if err := request.JSON(c, &input); err != nil {
		return input, err
	}
	if err := input.validate(); err != nil {
		return input, err
	}
	return input, nil
}
