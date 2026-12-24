package bookings

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h *Handler) CreateRequest(c echo.Context) error {
	var input createRequestInput
	if err := readInput(c, &input); err != nil {
		return err
	}
	return respond(c, http.StatusCreated)(h.service.CreateRequest(c.Request().Context(), userID(c), input))
}

func (h *Handler) ListMyRequests(c echo.Context) error {
	items, err := h.service.ListClientRequests(c.Request().Context(), userID(c))
	return respondList(c, items, err)
}

func (h *Handler) AcceptMyRequest(c echo.Context) error {
	target, err := readTarget(c, false)
	if err != nil {
		return err
	}
	var input acceptRequestInput
	if err := readInput(c, &input); err != nil {
		return err
	}
	return respond(c, http.StatusOK)(h.service.AcceptProposal(c.Request().Context(), target.userID, target.id, input.Version))
}

func (h *Handler) MoveMyRequest(c echo.Context) error {
	target, err := readTarget(c, false)
	if err != nil {
		return err
	}
	var input moveRequestInput
	if err := readInput(c, &input); err != nil {
		return err
	}
	return respond(c, http.StatusOK)(h.service.MoveRequest(c.Request().Context(), target.userID, target.id, input))
}

func (h *Handler) CancelMyRequest(c echo.Context) error {
	target, err := readTarget(c, false)
	if err != nil {
		return err
	}
	var input requestDecisionInput
	if err := readInput(c, &input); err != nil {
		return err
	}
	return respond(c, http.StatusOK)(h.service.CancelClientRequest(c.Request().Context(), target.userID, target.id, input))
}

func (h *Handler) ListPointRequests(c echo.Context) error {
	pointID, err := uuidParam(c, "point_id")
	if err != nil {
		return err
	}
	items, err := h.service.ListPointRequests(c.Request().Context(), userID(c), pointID)
	return respondList(c, items, err)
}

func (h *Handler) ConfirmRequest(c echo.Context) error {
	target, err := readTarget(c, true)
	if err != nil {
		return err
	}
	var input confirmRequestInput
	if err := readInput(c, &input); err != nil {
		return err
	}
	return respond(c, http.StatusOK)(h.service.ConfirmRequest(c.Request().Context(), target.userID, target.pointID, target.id, input))
}

func (h *Handler) RejectRequest(c echo.Context) error {
	return h.decideRequest(c, "rejected")
}

func (h *Handler) CancelPointRequest(c echo.Context) error {
	return h.decideRequest(c, "cancelled")
}

func (h *Handler) decideRequest(c echo.Context, targetStatus string) error {
	target, err := readTarget(c, true)
	if err != nil {
		return err
	}
	var input requestDecisionInput
	if err := readInput(c, &input); err != nil {
		return err
	}
	return respond(c, http.StatusOK)(h.service.DecideRequest(c.Request().Context(), target.userID, target.pointID, target.id, targetStatus, input))
}

func (h *Handler) ProposeRequestTime(c echo.Context) error {
	target, err := readTarget(c, true)
	if err != nil {
		return err
	}
	var input proposeRequestTimeInput
	if err := readInput(c, &input); err != nil {
		return err
	}
	return respond(c, http.StatusOK)(h.service.ProposeRequestTime(c.Request().Context(), target.userID, target.pointID, target.id, input))
}
