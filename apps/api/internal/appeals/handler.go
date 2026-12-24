// Package appeals handles requests for the ownership of a service card from
// people who cannot use the phone claim. The current owner is asked, an
// administrator decides, and nothing changes hands automatically.
package appeals

import (
	"mime"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
)

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// OwnAppeal is what the applicant sees.
type OwnAppeal struct {
	ID              string     `json:"id"`
	PointID         string     `json:"point_id"`
	PointName       string     `json:"point_name"`
	Status          string     `json:"status"`
	OwnerDeadline   *time.Time `json:"owner_deadline"`
	DecisionComment string     `json:"decision_comment"`
	DecidedAt       *time.Time `json:"decided_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

// OwnerAppeal is what the current owner sees: neither the applicant's phone nor
// the documents.
type OwnerAppeal struct {
	ID            string     `json:"id"`
	Status        string     `json:"status"`
	OwnerDeadline *time.Time `json:"owner_deadline"`
	OwnerResponse string     `json:"owner_response"`
	CreatedAt     time.Time  `json:"created_at"`
}

type Document struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	SizeBytes   int    `json:"size_bytes"`
}

type Event struct {
	Event     string    `json:"event"`
	Actor     string    `json:"actor"`
	Role      string    `json:"role"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}

// AdminAppeal has both sides, the documents and the history of the card.
type AdminAppeal struct {
	ID               string     `json:"id"`
	PointID          string     `json:"point_id"`
	PointName        string     `json:"point_name"`
	PointAddress     string     `json:"point_address"`
	Status           string     `json:"status"`
	ApplicantPhone   string     `json:"applicant_phone"`
	Position         string     `json:"position"`
	Comment          string     `json:"comment"`
	OwnerPhones      []string   `json:"owner_phones"`
	OwnerDeadline    *time.Time `json:"owner_deadline"`
	OwnerResponse    string     `json:"owner_response"`
	OwnerRespondedAt *time.Time `json:"owner_responded_at"`
	// CanApprove is false while the owner still has time to answer.
	CanApprove      bool       `json:"can_approve"`
	DecisionComment string     `json:"decision_comment"`
	DecidedAt       *time.Time `json:"decided_at"`
	Version         int        `json:"version"`
	CreatedAt       time.Time  `json:"created_at"`
	Documents       []Document `json:"documents"`
	History         []Event    `json:"history"`
	AccessHistory   []Event    `json:"access_history"`
}

type Handler struct {
	service *service
}

// NewHandler stores documents in privateDir, which must not be served publicly.
func NewHandler(pool *pgxpool.Pool, privateDir string) *Handler {
	return &Handler{service: &service{pool: pool, documents: documentStorage{dir: privateDir}}}
}

func (h *Handler) Register(e *echo.Echo, requireAuth echo.MiddlewareFunc) {
	e.POST("/api/v1/service/appeals", h.Create, requireAuth)
	e.GET("/api/v1/service/appeals", h.ListOwn, requireAuth)
	e.GET("/api/v1/service/points/:id/appeals", h.ListForOwner, requireAuth)
	e.POST("/api/v1/service/points/:id/appeals/:appeal_id/response", h.Respond, requireAuth)

	admin := []echo.MiddlewareFunc{requireAuth, auth.RequireRoles("admin")}
	e.GET("/api/v1/admin/appeals", h.AdminList, admin...)
	e.POST("/api/v1/admin/appeals/:id/review", h.StartReview, admin...)
	e.POST("/api/v1/admin/appeals/:id/approve", h.Approve, admin...)
	e.POST("/api/v1/admin/appeals/:id/decline", h.Decline, admin...)
	e.GET("/api/v1/admin/appeals/:id/documents/:document_id", h.AdminDocument, admin...)
}

func (h *Handler) Create(c echo.Context) error {
	userID := auth.PrincipalFromContext(c).UserID
	// Checked before the body: a refused request must not cost 50 MiB of upload.
	if err := h.service.checkCreationLimit(c.Request().Context(), h.service.pool, userID); err != nil {
		return err
	}
	form, err := readAppealForm(c)
	if err != nil {
		return err
	}
	pointID, position, comment := form.fields["point_id"], form.fields["position"], form.fields["comment"]
	if !uuidPattern.MatchString(pointID) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point id")
	}
	if length := len([]rune(position)); length < 2 || length > 200 {
		return echo.NewHTTPError(http.StatusBadRequest, "Position must contain between 2 and 200 characters")
	}
	if length := len([]rune(comment)); length < 10 || length > 2000 {
		return echo.NewHTTPError(http.StatusBadRequest, "Comment must contain between 10 and 2000 characters")
	}
	if len(form.documents) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "At least one document is required")
	}
	appeal, err := h.service.create(c.Request().Context(), userID, pointID, position, comment, form.documents)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, appeal)
}

func (h *Handler) ListOwn(c echo.Context) error {
	items, err := h.service.listOwn(c.Request().Context(), h.service.pool, auth.PrincipalFromContext(c).UserID, "")
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) ListForOwner(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point id")
	}
	items, err := h.service.listForOwner(c.Request().Context(), c.Param("id"), auth.PrincipalFromContext(c).UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) Respond(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) || !uuidPattern.MatchString(c.Param("appeal_id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid auto service point or appeal id")
	}
	var input struct {
		Comment string `json:"comment"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	comment := strings.TrimSpace(input.Comment)
	if length := len([]rune(comment)); length < 3 || length > 2000 {
		return echo.NewHTTPError(http.StatusBadRequest, "Comment must contain between 3 and 2000 characters")
	}
	if err := h.service.respond(
		c.Request().Context(), c.Param("id"), c.Param("appeal_id"), auth.PrincipalFromContext(c).UserID, comment,
	); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) AdminList(c echo.Context) error {
	status := c.QueryParam("status")
	if status == "" {
		status = "open"
	}
	if status != "open" && status != "approved" && status != "declined" {
		return echo.NewHTTPError(http.StatusBadRequest, "Unknown appeal status")
	}
	limit := 100
	if c.QueryParam("limit") == "1" {
		limit = 1 // The dashboard needs only the total.
	}
	items, total, err := h.service.adminList(c.Request().Context(), status, limit)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items, "total": total})
}

func (h *Handler) StartReview(c echo.Context) error { return h.decide(c, "under_review") }
func (h *Handler) Approve(c echo.Context) error     { return h.decide(c, "approved") }
func (h *Handler) Decline(c echo.Context) error     { return h.decide(c, "declined") }

func (h *Handler) decide(c echo.Context, status string) error {
	if !uuidPattern.MatchString(c.Param("id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid appeal id")
	}
	var input struct {
		Version int    `json:"version"`
		Comment string `json:"comment"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	comment := strings.TrimSpace(input.Comment)
	if input.Version < 1 || len([]rune(comment)) > 2000 {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid decision version or comment")
	}
	if status == "declined" && comment == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "A reason is required")
	}
	if err := h.service.decide(
		c.Request().Context(), c.Param("id"), auth.PrincipalFromContext(c).UserID, status, comment, input.Version,
	); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) AdminDocument(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) || !uuidPattern.MatchString(c.Param("document_id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid appeal or document id")
	}
	document, data, err := h.service.loadDocument(c.Request().Context(), c.Param("id"), c.Param("document_id"))
	if err != nil {
		return err
	}
	header := c.Response().Header()
	header.Set(echo.HeaderContentDisposition, mime.FormatMediaType("attachment", map[string]string{"filename": document.Name}))
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	header.Set("Cache-Control", "private, no-store")
	return c.Blob(http.StatusOK, document.ContentType, data)
}
