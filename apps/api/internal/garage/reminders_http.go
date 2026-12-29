package garage

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

const maxRemindersAtOnce = 20

func (h *Handler) CreateReminder(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle id")
	}
	input, err := decodeReminderInput(c)
	if err != nil {
		return err
	}
	if err := input.requireDue(); err != nil {
		return err
	}
	principal := auth.PrincipalFromContext(c)
	reminders, err := h.reminders.create(c.Request().Context(), principal.UserID, c.Param("id"), []maintenanceReminderInput{input})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, reminders[0])
}

// CreateReminders saves the set of usual reminders of a new car: all or none.
func (h *Handler) CreateReminders(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid vehicle id")
	}
	var input struct {
		Items []maintenanceReminderInput `json:"items"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if len(input.Items) == 0 || len(input.Items) > maxRemindersAtOnce {
		return echo.NewHTTPError(http.StatusBadRequest, "Between 1 and 20 reminders are required")
	}
	for index := range input.Items {
		if err := input.Items[index].validate(); err != nil {
			return err
		}
		if err := input.Items[index].requireDue(); err != nil {
			return err
		}
	}
	principal := auth.PrincipalFromContext(c)
	reminders, err := h.reminders.create(c.Request().Context(), principal.UserID, c.Param("id"), input.Items)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, map[string]any{"items": reminders})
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
