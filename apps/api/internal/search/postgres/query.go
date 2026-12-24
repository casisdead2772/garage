package postgres

import (
	"fmt"
	"strings"

	"pasat/apps/api/internal/search"
)

const openNowCondition = `EXISTS (
	SELECT 1
	FROM auto_service_point_opening_hours oh
	WHERE oh.point_id = s.id
		AND NOT oh.is_closed
		AND oh.weekday = EXTRACT(ISODOW FROM CURRENT_TIMESTAMP AT TIME ZONE s.time_zone)::smallint - 1
		AND oh.local_minutes @> (
			EXTRACT(HOUR FROM CURRENT_TIMESTAMP AT TIME ZONE s.time_zone)::integer * 60
			+ EXTRACT(MINUTE FROM CURRENT_TIMESTAMP AT TIME ZONE s.time_zone)::integer
		)
)`

func conditions(query search.Query, includeCursor bool) ([]string, []any) {
	return conditionsWithDocuments(query, includeCursor, searchDocuments("polish"))
}

func conditionsWithDocuments(query search.Query, includeCursor bool, documents searchDocumentSet) ([]string, []any) {
	conditions := []string{"s.is_active"}
	args := make([]any, 0)
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}

	if query.Text != "" {
		args = append(args, query.SearchText, likePattern(query.Text))
		queryPosition := len(args) - 1
		patternPosition := len(args)
		conditions = append(conditions, fmt.Sprintf(`(
			(%[3]s) @@ replace(websearch_to_tsquery(%[4]s, $%[1]d)::text, ' & ', ' | ')::tsquery
			OR s.name ILIKE $%[2]d ESCAPE '\' OR COALESCE(s.name_ru, '') ILIKE $%[2]d ESCAPE '\'
			OR COALESCE(s.address, '') ILIKE $%[2]d ESCAPE '\'
			OR COALESCE(s.phone_normalized, '') ILIKE $%[2]d ESCAPE '\'
			OR COALESCE(s.brand, '') ILIKE $%[2]d ESCAPE '\'
		)`, queryPosition, patternPosition, documents.full, documents.quotedLanguage))
	}
	if len(query.Categories) > 0 {
		add("s.category = ANY($%d::text[])", query.Categories)
	}
	if len(query.Tags) > 0 {
		add(`EXISTS (
			SELECT 1
			FROM auto_service_point_tags pt
			JOIN tags t ON t.id = pt.tag_id AND t.is_active
			WHERE pt.auto_service_point_id = s.id
				AND t.kind IN ('specialization', 'vehicle_make')
				AND t.slug = ANY($%d::text[])
		)`, query.Tags)
	}
	if len(query.Makes) > 0 {
		add(`EXISTS (
			SELECT 1
			FROM auto_service_point_tags pt
			JOIN tags t ON t.id = pt.tag_id AND t.is_active
			WHERE pt.auto_service_point_id = s.id
				AND t.kind = 'vehicle_make'
				AND t.slug = ANY($%d::text[])
		)`, query.Makes)
	}
	if query.PriceCategory != "" {
		add("s.price_category = $%d", query.PriceCategory)
	}
	if query.HasPhone {
		conditions = append(conditions, "COALESCE(s.phone_normalized, s.phone, '') <> ''")
	}
	if query.HasWebsite {
		conditions = append(conditions, "COALESCE(s.website, '') <> ''")
	}
	if query.HasAddress {
		conditions = append(conditions, "COALESCE(s.address, '') <> ''")
	}
	if query.ExcludeDuplicates {
		conditions = append(conditions, "NOT ('possible_duplicate' = ANY(s.quality_flags))")
	}
	if query.OpenNow {
		conditions = append(conditions, openNowCondition)
	}
	if query.Radius != nil {
		args = append(args, query.Radius.Longitude, query.Radius.Latitude, query.Radius.RadiusMeters)
		longitudePosition := len(args) - 2
		conditions = append(conditions, fmt.Sprintf(
			"ST_DWithin(s.location, ST_SetSRID(ST_MakePoint($%d, $%d), 4326)::geography, $%d)",
			longitudePosition, longitudePosition+1, longitudePosition+2,
		))
	}
	if includeCursor && query.RawCursor != "" {
		add("s.id > $%d::uuid", query.RawCursor)
	}
	return conditions, args
}

func likePattern(value string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
	return "%" + escaped + "%"
}
