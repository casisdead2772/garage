package members

import (
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/phonenumber"
	"pasat/apps/api/internal/request"
)

var (
	uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

type Member struct {
	UserID      string    `json:"user_id"`
	Phone       string    `json:"phone"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	IsYou       bool      `json:"is_you"`
	CreatedAt   time.Time `json:"created_at"`
}

type Invitation struct {
	ID        string    `json:"id"`
	Phone     string    `json:"phone"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

// createdInvitation tells the owner when the person has to be told in another
// way: the number of messages is limited, the invitation itself works anyway.
type createdInvitation struct {
	Invitation
	MessageSent bool `json:"message_sent"`
}

type accessList struct {
	Members     []Member     `json:"members"`
	Invitations []Invitation `json:"invitations"`
}

type Handler struct {
	service *service
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{service: &service{pool: pool}}
}

func (h *Handler) Register(e *echo.Echo, requireAuth echo.MiddlewareFunc) {
	e.GET("/api/v1/service/summary", h.Summary, requireAuth)
	e.GET("/api/v1/service/points/:id/members", h.List, requireAuth)
	e.PATCH("/api/v1/service/points/:id/members/:user_id", h.ChangeRole, requireAuth)
	e.DELETE("/api/v1/service/points/:id/members/:user_id", h.Remove, requireAuth)
	e.POST("/api/v1/service/points/:id/invitations", h.Invite, requireAuth)
	e.DELETE("/api/v1/service/points/:id/invitations/:invitation_id", h.RevokeInvitation, requireAuth)
}

// Summary tells the site header whether the person has services. It is cheap
// and changes nothing.
func (h *Handler) Summary(c echo.Context) error {
	points, invitations, err := h.service.summary(c.Request().Context(), auth.PrincipalFromContext(c).UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]int{"points": points, "invitations": invitations})
}

func (h *Handler) List(c echo.Context) error {
	pointID, err := pathID(c, "id")
	if err != nil {
		return err
	}
	list, err := h.service.list(c.Request().Context(), pointID, auth.PrincipalFromContext(c).UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, list)
}

func (h *Handler) Invite(c echo.Context) error {
	pointID, err := pathID(c, "id")
	if err != nil {
		return err
	}
	var input struct {
		Phone string `json:"phone"`
		Role  string `json:"role"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	phone, err := phonenumber.Normalize(input.Phone)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Phone must use international E.164 format")
	}
	// Ownership is never given to a number that may contain a typing mistake:
	// the person joins first, then the owner changes the role.
	if input.Role != "manager" && input.Role != "staff" {
		return echo.NewHTTPError(http.StatusBadRequest, "Role must be manager or staff")
	}
	invitation, err := h.service.invite(
		c.Request().Context(), pointID, auth.PrincipalFromContext(c).UserID, phone, input.Role,
	)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, invitation)
}

func (h *Handler) RevokeInvitation(c echo.Context) error {
	pointID, err := pathID(c, "id")
	if err != nil {
		return err
	}
	invitationID, err := pathID(c, "invitation_id")
	if err != nil {
		return err
	}
	if err := h.service.revokeInvitation(
		c.Request().Context(), pointID, auth.PrincipalFromContext(c).UserID, invitationID,
	); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) ChangeRole(c echo.Context) error {
	pointID, err := pathID(c, "id")
	if err != nil {
		return err
	}
	memberID, err := pathID(c, "user_id")
	if err != nil {
		return err
	}
	var input struct {
		Role string `json:"role"`
	}
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	if input.Role != "owner" && input.Role != "manager" && input.Role != "staff" {
		return echo.NewHTTPError(http.StatusBadRequest, "Role must be owner, manager or staff")
	}
	if err := h.service.changeRole(
		c.Request().Context(), pointID, auth.PrincipalFromContext(c).UserID, memberID, input.Role,
	); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) Remove(c echo.Context) error {
	pointID, err := pathID(c, "id")
	if err != nil {
		return err
	}
	memberID, err := pathID(c, "user_id")
	if err != nil {
		return err
	}
	if err := h.service.remove(
		c.Request().Context(), pointID, auth.PrincipalFromContext(c).UserID, memberID,
	); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func pathID(c echo.Context, name string) (string, error) {
	value := c.Param(name)
	if !uuidPattern.MatchString(value) {
		return "", echo.NewHTTPError(http.StatusBadRequest, "Invalid id")
	}
	return strings.ToLower(value), nil
}
