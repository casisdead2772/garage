package postgres

import (
	"fmt"
	"strconv"
	"strings"

	"pasat/apps/api/internal/search"
)

// TODO: Restore moderation filtering after the skeleton stage; all tag links currently affect ranking.
const searchTagsLateralJoin = `
	LEFT JOIN LATERAL (
		SELECT
			string_agg(concat_ws(' ', t.name_ru, replace(t.slug, '-', ' ')), ' ')
				FILTER (WHERE t.kind = 'specialization') AS work_text,
			string_agg(concat_ws(' ', t.name_ru, replace(t.slug, '-', ' ')), ' ')
				FILTER (WHERE t.kind = 'vehicle_make') AS make_text
		FROM auto_service_point_tags pt
		JOIN tags t ON t.id = pt.tag_id AND t.is_active
		WHERE pt.auto_service_point_id = s.id
			AND t.kind IN ('specialization', 'vehicle_make')
	) search_tags ON true
`

type searchDocumentSet struct {
	name           string
	make           string
	work           string
	text           string
	primary        string
	full           string
	quotedLanguage string
}

func searchDocuments(language string) searchDocumentSet {
	quotedLanguage := `'` + strings.ReplaceAll(language, `'`, `''`) + `'`
	documents := searchDocumentSet{
		quotedLanguage: quotedLanguage,
		name:           `setweight(to_tsvector(` + quotedLanguage + `, concat_ws(' ', s.name, COALESCE(s.name_ru, ''), COALESCE(s.brand, ''))), 'A')`,
		make:           `setweight(to_tsvector(` + quotedLanguage + `, COALESCE(search_tags.make_text, '')), 'A')`,
		work:           `setweight(to_tsvector(` + quotedLanguage + `, COALESCE(search_tags.work_text, '')), 'A')`,
		text:           `setweight(to_tsvector(` + quotedLanguage + `, concat_ws(' ', COALESCE(s.address, ''), COALESCE(s.city, ''), COALESCE(s.description, ''))), 'C')`,
	}
	documents.primary = documents.name + ` || ` + documents.make + ` || ` + documents.work
	documents.full = documents.primary + ` || ` + documents.text
	return documents
}

func scoredPointsQuery(query search.Query) (string, []any) {
	return scoredPointsQueryWithLanguage(query, "polish")
}

func scoredPointsQueryWithLanguage(query search.Query, language string) (string, []any) {
	documents := searchDocuments(language)
	conditions, args := conditionsWithDocuments(query, false, documents)
	rankExpression := "0::double precision"
	if query.Text != "" {
		quotedLanguage := `'` + strings.ReplaceAll(language, `'`, `''`) + `'`
		orQuery := `replace(websearch_to_tsquery(` + quotedLanguage + `, $1)::text, ' & ', ' | ')::tsquery`
		rankParts := []string{
			`CASE WHEN lower(s.name) = lower($1) OR lower(COALESCE(s.name_ru, '')) = lower($1) THEN 1000 ELSE 0 END`,
			fmt.Sprintf(`CASE WHEN (%s) @@ websearch_to_tsquery(%s, $1) THEN 100 ELSE 0 END`, documents.primary, quotedLanguage),
		}
		for _, field := range []struct {
			weight   float64
			document string
		}{
			{weight: query.Weights.Name, document: documents.name},
			{weight: query.Weights.VehicleMake, document: documents.make},
			{weight: query.Weights.Work, document: documents.work},
			{weight: query.Weights.Text, document: documents.text},
		} {
			if field.weight == 0 {
				continue
			}
			rankParts = append(rankParts, fmt.Sprintf(`%s * ts_rank_cd((%s), %s)`, strconv.FormatFloat(field.weight, 'g', -1, 64), field.document, orQuery))
		}
		rankExpression = "(" + strings.Join(rankParts, " + ") + ")::double precision"
	}

	distanceExpression := "0::double precision"
	if query.Radius != nil {
		args = append(args, query.Radius.Longitude, query.Radius.Latitude)
		longitudePosition := len(args) - 1
		distanceExpression = fmt.Sprintf(
			"ST_Distance(s.location, ST_SetSRID(ST_MakePoint($%d, $%d), 4326)::geography)",
			longitudePosition, longitudePosition+1,
		)
	}

	querySQL := fmt.Sprintf(`
		WITH scored_points AS (
			SELECT
				s.id,
				%s AS search_rank,
				%s AS distance_meters,
				CASE WHEN s.verification_status = 'verified' THEN 1 ELSE 0 END AS verification_rank,
				(
					CASE WHEN COALESCE(s.phone_normalized, s.phone, '') <> '' THEN 1 ELSE 0 END
					+ CASE WHEN COALESCE(s.website, '') <> '' THEN 1 ELSE 0 END
					+ CASE WHEN COALESCE(s.address, '') <> '' THEN 1 ELSE 0 END
					+ CASE WHEN COALESCE(s.description, '') <> '' THEN 1 ELSE 0 END
				) AS completeness_rank
			FROM auto_service_points s
			%s
			WHERE %s
		)
	`, rankExpression, distanceExpression, searchTagsLateralJoin, strings.Join(conditions, " AND "))
	return querySQL, args
}
