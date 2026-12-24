package dictionary

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/request"
	"pasat/apps/api/internal/textmatch"
)

const maxAliasLength = 80

var (
	uuidPattern   = regexp.MustCompile(`^[0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)
	localePattern = regexp.MustCompile(`^[a-z]{2}$`)
)

func (d *Dictionary) Register(e *echo.Echo, requireAuth echo.MiddlewareFunc) {
	e.GET("/api/v1/dictionary/makes", d.listMakes)
	e.GET("/api/v1/dictionary/works", d.listWorks)

	admin := []echo.MiddlewareFunc{requireAuth, auth.RequireRoles("admin")}
	e.GET("/api/v1/admin/tags", d.listAdminTags, admin...)
	e.POST("/api/v1/admin/tags/:id/aliases", d.createAlias, admin...)
	e.DELETE("/api/v1/admin/tags/:id/aliases/:alias_id", d.removeAlias, admin...)
}

func publicTag(tag *Tag) makeResponse {
	aliases := make([]string, 0, len(tag.Aliases))
	for _, alias := range tag.Aliases {
		aliases = append(aliases, alias.Alias)
	}
	return makeResponse{
		ID: tag.ID, Slug: tag.Slug, NameRU: tag.NameRU, SortOrder: tag.SortOrder,
		ServicesCount: tag.ServicesCount, Aliases: aliases,
	}
}

func (d *Dictionary) listMakes(c echo.Context) error {
	snapshot, err := d.Snapshot(c.Request().Context())
	if err != nil {
		return err
	}
	items := make([]makeResponse, 0, len(snapshot.Makes))
	for _, tag := range snapshot.Makes {
		items = append(items, publicTag(tag))
	}
	return c.JSON(http.StatusOK, listResponse[makeResponse]{Items: items})
}

var workGroups = []string{"maintenance", "brakes", "wheels", "engine", "electrics", "body", "care"}

// groupOrder puts works without a group last.
func groupOrder(group *string) int {
	if group != nil {
		if index := slices.Index(workGroups, *group); index >= 0 {
			return index
		}
	}
	return len(workGroups)
}

func (d *Dictionary) listWorks(c echo.Context) error {
	snapshot, err := d.Snapshot(c.Request().Context())
	if err != nil {
		return err
	}
	items := make([]workResponse, 0, len(snapshot.Works))
	for _, tag := range snapshot.Works {
		items = append(items, workResponse{
			makeResponse: publicTag(tag), Level: tag.Level, WorkGroup: tag.WorkGroup,
			DefaultIntervalKM: tag.DefaultIntervalKM, DefaultIntervalMonths: tag.DefaultIntervalMonths,
		})
	}
	// Lists of works are shown by group; inside a group the popular ones stay first.
	slices.SortStableFunc(items, func(a, b workResponse) int { return groupOrder(a.WorkGroup) - groupOrder(b.WorkGroup) })
	return c.JSON(http.StatusOK, listResponse[workResponse]{Items: items})
}

func (d *Dictionary) listAdminTags(c echo.Context) error {
	tags, err := d.listTags(c.Request().Context())
	if err != nil {
		return err
	}
	items := make([]adminTagResponse, 0, len(tags))
	for _, tag := range tags {
		items = append(items, adminTagResponse{
			ID: tag.ID, Kind: tag.Kind, Slug: tag.Slug, NameRU: tag.NameRU, WorkGroup: tag.WorkGroup, Aliases: tag.Aliases,
		})
	}
	return c.JSON(http.StatusOK, listResponse[adminTagResponse]{Items: items})
}

func (d *Dictionary) createAlias(c echo.Context) error {
	tagID := c.Param("id")
	if !uuidPattern.MatchString(tagID) {
		return echo.NewHTTPError(http.StatusBadRequest, "id must be a UUID")
	}
	var input aliasInput
	if err := request.JSON(c, &input); err != nil {
		return err
	}
	input.Alias = strings.Join(strings.Fields(input.Alias), " ")
	if input.Locale == "" {
		input.Locale = "ru"
	}
	if textmatch.Normalize(input.Alias) == "" || utf8.RuneCountInString(input.Alias) > maxAliasLength {
		return echo.NewHTTPError(http.StatusBadRequest, "alias must contain letters or digits and at most 80 characters")
	}
	if !localePattern.MatchString(input.Locale) {
		return echo.NewHTTPError(http.StatusBadRequest, "locale must be a two-letter language code")
	}
	alias, err := d.addAlias(c.Request().Context(), tagID, input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, alias)
}

func (d *Dictionary) removeAlias(c echo.Context) error {
	if !uuidPattern.MatchString(c.Param("id")) || !uuidPattern.MatchString(c.Param("alias_id")) {
		return echo.NewHTTPError(http.StatusBadRequest, "id must be a UUID")
	}
	if err := d.deleteAlias(c.Request().Context(), c.Param("id"), c.Param("alias_id")); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}
