package serviceprofile

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

func (h *Handler) ListSpecializationTags(c echo.Context) error {
	return h.listActiveRequestableTags(c, "specialization")
}

func (h *Handler) ListVehicleMakes(c echo.Context) error {
	return h.listActiveRequestableTags(c, "vehicle_make")
}

func (h *Handler) listActiveRequestableTags(c echo.Context, kind string) error {
	items, err := h.service().ListActiveRequestableTags(c.Request().Context(), kind)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) ListPointTags(c echo.Context) error {
	pointID := c.Param("id")
	if !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point id")
	}
	principal := auth.PrincipalFromContext(c)
	items, err := h.service().ListPointTags(c.Request().Context(), pointID, principal.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) RequestTag(c echo.Context) error {
	pointID := c.Param("id")
	if !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point id")
	}
	var input tagRequestInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if !uuidPattern.MatchString(input.TagID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid specialization tag id")
	}
	if err := normalizeEvidence(&input.Evidence); err != nil {
		return err
	}
	principal := auth.PrincipalFromContext(c)
	item, created, err := h.service().RequestTag(c.Request().Context(), pointID, principal.UserID, input)
	if err != nil {
		return err
	}
	if created {
		return c.JSON(http.StatusCreated, item)
	}
	return c.JSON(http.StatusOK, item)
}

func (h *Handler) ListTagRequests(c echo.Context) error {
	status := strings.TrimSpace(c.QueryParam("status"))
	if status == "" {
		status = "pending"
	}
	if status != "pending" && status != "verified" && status != "rejected" {
		return echo.NewHTTPError(http.StatusBadRequest, "Unknown tag request status")
	}
	limit := 50
	if raw := c.QueryParam("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 100 {
			return echo.NewHTTPError(http.StatusBadRequest, "Limit must be between 1 and 100")
		}
		limit = value
	}
	items, total, err := h.service().ListTagRequests(c.Request().Context(), status, limit)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items, "total": total})
}

func (h *Handler) ApproveTagRequest(c echo.Context) error {
	return h.decideTagRequest(c, "verified")
}

func (h *Handler) RejectTagRequest(c echo.Context) error {
	return h.decideTagRequest(c, "rejected")
}

func (h *Handler) decideTagRequest(c echo.Context, decision string) error {
	pointID, tagID := c.Param("point_id"), c.Param("tag_id")
	if !uuidPattern.MatchString(pointID) || !uuidPattern.MatchString(tagID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point or tag id")
	}
	var rejectionReason string
	if decision == "rejected" {
		var input rejectInput
		if err := request.JSON(c, &input); err != nil {
			return err
		}
		input.Reason = strings.TrimSpace(input.Reason)
		if input.Reason == "" || len([]rune(input.Reason)) > maxCommentLength {
			return echo.NewHTTPError(http.StatusBadRequest, "Rejection reason is required and must contain at most 2000 characters")
		}
		rejectionReason = input.Reason
	}
	principal := auth.PrincipalFromContext(c)
	item, err := h.service().DecideTagRequest(
		c.Request().Context(), pointID, tagID, principal.UserID, decision, rejectionReason,
	)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, item)
}
