package claims

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type Claim struct {
	ID                 string     `json:"id"`
	AutoServicePointID string     `json:"auto_service_point_id"`
	PointName          string     `json:"point_name"`
	RequesterID        string     `json:"requester_id"`
	RequesterPhone     string     `json:"requester_phone"`
	VerificationMethod string     `json:"verification_method"`
	Status             string     `json:"status"`
	RequesterComment   string     `json:"requester_comment"`
	DecisionComment    string     `json:"decision_comment"`
	ReviewerID         string     `json:"reviewer_id"`
	DecidedAt          *time.Time `json:"decided_at"`
	Version            int        `json:"version"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type Handler struct {
	service *service
}

func NewHandler(pool *pgxpool.Pool, options Options) *Handler {
	return &Handler{service: newService(pool, options)}
}

func (h *Handler) Register(e *echo.Echo, requireAuth echo.MiddlewareFunc) {
	e.POST("/api/v1/auto-service-points/:id/claims", h.Create, requireAuth)
	e.GET("/api/v1/service/claimable-points", h.SearchClaimable, requireAuth)
	e.GET("/api/v1/service/claimable-points/:id", h.GetClaimable, requireAuth)
	e.POST("/api/v1/service/claimable-points/:id/code", h.SendClaimCode, requireAuth)
	e.POST("/api/v1/service/claimable-points/:id/verify", h.VerifyClaimCode, requireAuth)

	admin := []echo.MiddlewareFunc{requireAuth, auth.RequireRoles("admin")}
	e.GET("/api/v1/admin/claims", h.List, admin...)
	e.POST("/api/v1/admin/claims/:id/approve", h.Approve, admin...)
	e.POST("/api/v1/admin/claims/:id/reject", h.Reject, admin...)
}

func (h *Handler) Create(c echo.Context) error {
	pointID := c.Param("id")
	if !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point id")
	}
	var input struct {
		VerificationMethod string `json:"verification_method"`
		Comment            string `json:"comment"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if input.VerificationMethod != "company_phone" && input.VerificationMethod != "manual" {
		return echo.NewHTTPError(http.StatusBadRequest, "Verification method must be company_phone or manual")
	}
	if len([]rune(strings.TrimSpace(input.Comment))) > 2000 {
		return echo.NewHTTPError(http.StatusBadRequest, "Comment must contain at most 2000 characters")
	}
	principal := auth.PrincipalFromContext(c)

	claim, err := h.service.create(
		c.Request().Context(), pointID, principal.UserID, input.VerificationMethod, input.Comment,
	)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, claim)
}

func (h *Handler) List(c echo.Context) error {
	status := strings.TrimSpace(c.QueryParam("status"))
	if status == "" {
		status = "pending"
	}
	if status != "pending" && status != "approved" && status != "rejected" && status != "cancelled" {
		return echo.NewHTTPError(http.StatusBadRequest, "Unknown claim status")
	}
	limit := 50
	if raw := c.QueryParam("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 100 {
			return echo.NewHTTPError(http.StatusBadRequest, "Limit must be between 1 and 100")
		}
		limit = value
	}

	items, total, err := h.service.list(c.Request().Context(), status, limit)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items, "total": total})
}

func (h *Handler) Approve(c echo.Context) error {
	return h.decide(c, "approved")
}

func (h *Handler) Reject(c echo.Context) error {
	return h.decide(c, "rejected")
}

func (h *Handler) decide(c echo.Context, decision string) error {
	claimID := c.Param("id")
	if !uuidPattern.MatchString(claimID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid claim id")
	}
	var input struct {
		Version int    `json:"version"`
		Comment string `json:"comment"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if input.Version < 1 || len([]rune(strings.TrimSpace(input.Comment))) > 2000 {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid decision version or comment")
	}
	principal := auth.PrincipalFromContext(c)

	claim, err := h.service.decide(
		c.Request().Context(), claimID, principal.UserID, decision, input.Version, input.Comment,
	)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, claim)
}
