package garage

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"

	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/textmatch"
)

const (
	makeTag = "vehicle_make"
	workTag = "specialization"
)

// optionalID tells an absent field from an explicit null.
type optionalID struct {
	Set   bool
	Value *string
}

func (id *optionalID) UnmarshalJSON(data []byte) error {
	id.Set = true
	id.Value = nil
	return json.Unmarshal(data, &id.Value)
}

func (id optionalID) validate(name string) error {
	if id.Value != nil && !uuidPattern.MatchString(*id.Value) {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid "+name)
	}
	return nil
}

// taggedText is a stored text together with the tag that was chosen for it.
type taggedText struct {
	text  string
	tagID *string
}

// resolveTag returns the tag to store next to the text. Clients that know
// nothing about tags keep the stored one until they change the text; a new
// text gets a tag only when it names exactly one.
func resolveTag(ctx context.Context, db querier, kind string, input optionalID, text string, stored *taggedText) (*string, error) {
	if !input.Set {
		if stored != nil && stored.text == text {
			return stored.tagID, nil
		}
		return matchTag(ctx, db, kind, text)
	}
	if input.Value == nil || stored != nil && stored.tagID != nil && *stored.tagID == *input.Value {
		return input.Value, nil
	}
	var exists bool
	if err := db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM tags WHERE id = $1::uuid AND kind = $2 AND is_active)
	`, *input.Value, kind).Scan(&exists); err != nil {
		return nil, fmt.Errorf("check garage tag: %w", err)
	}
	if !exists {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "The chosen make or work does not exist")
	}
	return input.Value, nil
}

// matchTag returns the tag that the text names, or nil when it names none or
// several. A name is stronger than an alias: aliases such as "диски" belong to
// several works.
func matchTag(ctx context.Context, db querier, kind, text string) (*string, error) {
	rows, err := db.Query(ctx, `
		SELECT t.id::text, t.name_ru, ARRAY(SELECT a.alias FROM tag_aliases a WHERE a.tag_id = t.id)
		FROM tags t WHERE t.kind = $1 AND t.is_active
	`, kind)
	if err != nil {
		return nil, fmt.Errorf("list garage tags: %w", err)
	}
	defer rows.Close()
	wanted := textmatch.Normalize(text)
	var byName, byAlias []string
	for rows.Next() {
		var id, name string
		var aliases []string
		if err := rows.Scan(&id, &name, &aliases); err != nil {
			return nil, fmt.Errorf("scan garage tag: %w", err)
		}
		if textmatch.Normalize(name) == wanted {
			byName = append(byName, id)
		} else if slices.ContainsFunc(aliases, func(alias string) bool { return textmatch.Normalize(alias) == wanted }) {
			byAlias = append(byAlias, id)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate garage tags: %w", err)
	}
	if len(byName) == 0 {
		byName = byAlias
	}
	if wanted == "" || len(byName) != 1 {
		return nil, nil
	}
	return &byName[0], nil
}

// MatchWorkTag finds the work that a text names; nil when it names none or several.
func MatchWorkTag(ctx context.Context, db querier, text string) (*string, error) {
	return matchTag(ctx, db, workTag, text)
}
