package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

const principalContextKey = "auth.principal"

func RequireAuth(manager *TokenManager, pool *pgxpool.Pool) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			header := c.Request().Header.Get(echo.HeaderAuthorization)
			if !strings.HasPrefix(header, "Bearer ") {
				return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
			}
			principal, err := manager.Parse(strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")))
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "Invalid or expired access token")
			}

			var status string
			var roles []string
			err = pool.QueryRow(c.Request().Context(), `
				SELECT u.status,
					COALESCE(array_agg(r.role) FILTER (WHERE r.role IS NOT NULL), '{}')
				FROM users u
				JOIN auth_sessions s ON s.user_id = u.id AND s.id = $2::uuid
				LEFT JOIN user_roles r ON r.user_id = u.id
				WHERE u.id = $1::uuid AND s.revoked_at IS NULL AND s.expires_at > now()
				GROUP BY u.status
			`, principal.UserID, principal.SessionID).Scan(&status, &roles)
			if errors.Is(err, pgx.ErrNoRows) {
				return echo.NewHTTPError(http.StatusUnauthorized, "Session is no longer active")
			}
			if err != nil {
				return err
			}
			if status != "active" {
				return echo.NewHTTPError(http.StatusForbidden, "User is blocked")
			}
			principal.Roles = roles
			c.Set(principalContextKey, Principal(principal))
			return next(c)
		}
	}
}

func RequireRoles(roles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			principal := PrincipalFromContext(c)
			if principal == nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
			}
			for _, role := range roles {
				if principal.HasRole(role) {
					return next(c)
				}
			}
			return echo.NewHTTPError(http.StatusForbidden, "Insufficient permissions")
		}
	}
}

func PrincipalFromContext(c echo.Context) *Principal {
	principal, ok := c.Get(principalContextKey).(Principal)
	if !ok {
		return nil
	}
	return &principal
}
