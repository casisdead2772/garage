package postgres

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"pasat/apps/api/internal/search"
)

// arguments collects query parameters and returns their placeholders.
type arguments struct{ values []any }

func (a *arguments) add(value any) string {
	a.values = append(a.values, value)
	return fmt.Sprintf("$%d", len(a.values))
}

const openNow = `s.id IN (SELECT point_id FROM open_now)`

// hoursConditions refer to the point s and its local time z.
var hoursConditions = map[string]string{
	search.HoursNow:      openNow,
	search.HoursToday:    openOn(`oh.weekday = z.weekday AND upper(oh.local_minutes) > z.minute`),
	search.HoursTomorrow: openOn(`oh.weekday = (z.weekday + 1) % 7`),
	search.HoursSaturday: openOn(`oh.weekday = 5`),
	search.HoursSunday:   openOn(`oh.weekday = 6`),
	search.HoursWeekend:  openOn(`oh.weekday IN (5, 6)`),
	// Half past midnight on any day.
	search.HoursNight: openOn(`oh.local_minutes @> 30`),
	search.HoursAlways: `7 = (
		SELECT count(*) FROM auto_service_point_opening_hours oh
		WHERE oh.point_id = s.id AND NOT oh.is_closed AND oh.local_minutes = int4range(0, 1440)
	)`,
}

func openOn(condition string) string {
	return `EXISTS (
		SELECT 1 FROM auto_service_point_opening_hours oh
		WHERE oh.point_id = s.id AND NOT oh.is_closed AND ` + condition + `
	)`
}

// timeTables gives the local time per time zone and the points open at that moment.
func timeTables(at string) string {
	return fmt.Sprintf(`
		zones AS MATERIALIZED (
			SELECT time_zone,
				EXTRACT(ISODOW FROM %[1]s::timestamptz AT TIME ZONE time_zone)::integer - 1 AS weekday,
				EXTRACT(HOUR FROM %[1]s::timestamptz AT TIME ZONE time_zone)::integer * 60
					+ EXTRACT(MINUTE FROM %[1]s::timestamptz AT TIME ZONE time_zone)::integer AS minute
			FROM (SELECT DISTINCT time_zone FROM auto_service_points WHERE is_active) used
		)`, at)
}

// filterConditions are the filters chosen in the interface.
func filterConditions(query search.Query, args *arguments) []string {
	var conditions []string
	if len(query.Categories) > 0 {
		conditions = append(conditions, "s.category = ANY("+args.add(query.Categories)+"::text[])")
	}
	// TODO: Restore moderation filtering after the skeleton stage; all tag links currently count.
	tagCondition := func(kinds string, slugs []string) string {
		return `EXISTS (
			SELECT 1
			FROM auto_service_point_tags pt
			JOIN tags t ON t.id = pt.tag_id AND t.is_active
			WHERE pt.auto_service_point_id = s.id AND t.kind IN (` + kinds + `)
				AND t.slug = ANY(` + args.add(slugs) + `::text[])
		)`
	}
	if len(query.Tags) > 0 {
		conditions = append(conditions, tagCondition("'specialization', 'vehicle_make'", query.Tags))
	}
	if len(query.Makes) > 0 {
		conditions = append(conditions, tagCondition("'vehicle_make'", query.Makes))
	}
	if query.PriceCategory != "" {
		conditions = append(conditions, "s.price_category = "+args.add(query.PriceCategory))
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
		conditions = append(conditions, hoursConditions[search.HoursNow])
	}
	if query.Radius != nil {
		conditions = append(conditions, within(*query.Radius, args))
	}
	return conditions
}

func point(latitude, longitude float64, args *arguments) string {
	return fmt.Sprintf("ST_SetSRID(ST_MakePoint(%s::float8, %s::float8), 4326)::geography", args.add(longitude), args.add(latitude))
}

func within(circle search.RadiusFilter, args *arguments) string {
	return fmt.Sprintf("ST_DWithin(s.location, %s, %s::float8)", point(circle.Latitude, circle.Longitude, args), args.add(circle.RadiusMeters))
}

// phoneEnds matches the public numbers of a card. Numbers added by its members or by an
// administrator are not shown to anyone else, so they must not lead to the card either.
func phoneEnds(digits string, args *arguments) string {
	reversed := []rune(digits)
	slices.Reverse(reversed)
	return fmt.Sprintf(`s.id IN (
		SELECT auto_service_point_id FROM service_point_phones
		WHERE (is_primary OR source = 'card') AND reverse(phone) LIKE %[1]s
		UNION ALL
		SELECT id FROM auto_service_points
		WHERE reverse(regexp_replace(COALESCE(phone_normalized, phone, ''), '[^0-9]', '', 'g')) LIKE %[1]s
	)`, args.add(string(reversed)+"%"))
}

const textConfiguration = "'russian'"

func textQuery(expression string, args *arguments) string {
	return "to_tsquery(" + textConfiguration + ", " + args.add(expression) + ")"
}

// How a service relates to a recognised work or make. Later kinds only add services that no
// earlier one has found.
const (
	fitOfferPriced = 1.0
	fitOffer       = 0.6
	fitTag         = 0.45
	fitCategory    = 0.4
	fitMention     = 0.2
)

// workTable lists the points that do the work, with the best evidence and the lowest price.
// Offers without a work tag are recognised by their names.
func workTable(group search.TagGroup, args *arguments) string {
	tags, mention := args.add(group.TagIDs), textQuery(group.Mention, args)
	return fmt.Sprintf(`
		SELECT point_id, max(fit) AS fit, min(price) AS price
		FROM (
			SELECT auto_service_point_id AS point_id, price_minor AS price,
				CASE WHEN price_minor IS NULL THEN %[3]g ELSE %[4]g END::float8 AS fit
			FROM services
			WHERE is_active AND work_tag_id = ANY(%[1]s::uuid[])
			UNION ALL
			SELECT auto_service_point_id, price_minor, CASE WHEN price_minor IS NULL THEN %[3]g ELSE %[4]g END::float8
			FROM services
			WHERE is_active AND work_tag_id IS NULL AND search_document @@ %[9]s
			UNION ALL
			SELECT auto_service_point_id, NULL, %[5]g FROM auto_service_point_tags WHERE tag_id = ANY(%[1]s::uuid[])
			UNION ALL
			SELECT id, NULL, %[6]g FROM auto_service_points WHERE is_active AND category = ANY(%[8]s::text[])
			UNION ALL
			SELECT id, NULL, %[7]g FROM auto_service_points WHERE is_active AND search_document @@ %[2]s
		) evidence
		GROUP BY point_id`,
		tags, mention, fitOffer, fitOfferPriced, fitTag, fitCategory, fitMention, args.add(group.Categories), textQuery(group.Offer, args))
}

func makeTable(group search.TagGroup, args *arguments) string {
	tags, mention := args.add(group.TagIDs), textQuery(group.Mention, args)
	return fmt.Sprintf(`
		SELECT point_id, max(fit) AS fit
		FROM (
			SELECT auto_service_point_id AS point_id, 1.0::float8 AS fit FROM auto_service_point_tags WHERE tag_id = ANY(%[1]s::uuid[])
			UNION ALL
			SELECT id, 0.5 FROM auto_service_points WHERE is_active AND search_document @@ %[2]s
		) evidence
		GROUP BY point_id`, tags, mention)
}

// Points of the score. A priced offer outweighs everything below it together; so does the make
// for the signals after it.
const (
	exactNameScore    = 1000.0
	workScore         = 10.0 // times the configured weight
	makeScore         = 4.0
	carMakeScore      = 3.0
	nameScore         = 20.0
	wordScore         = 1.0
	distanceScore     = 30.0
	nearScore         = 300.0
	cheapScore        = 1000.0
	cheapSegmentScore = 60.0
	openScore         = 10.0
	verifiedScore     = 6.0
	completeScore     = 0.7 // for each filled part of the card, six in total
)

// scoredPoints builds the common table expressions up to "scored": every matching point with its score.
func scoredPoints(query search.Query, plan search.Plan, at time.Time) (string, *arguments) {
	args := &arguments{}
	tables := []string{timeTables(args.add(at))}
	conditions := []string{"s.is_active"}
	var joins, scores []string
	term := func(format string, values ...any) { scores = append(scores, fmt.Sprintf(format, values...)) }

	var prices []string
	for index, group := range plan.Works {
		name := fmt.Sprintf("work_%d", index)
		tables = append(tables, name+" AS MATERIALIZED ("+workTable(group, args)+")")
		conditions = append(conditions, "s.id IN (SELECT point_id FROM "+name+")")
		joins = append(joins, "LEFT JOIN "+name+" ON "+name+".point_id = s.id")
		term("%g * COALESCE(%s.fit, 0)", workScore*query.Weights.Work/float64(len(plan.Works)), name)
		prices = append(prices, name+".price")
	}
	for index, group := range plan.Makes {
		name := fmt.Sprintf("make_%d", index)
		tables = append(tables, name+" AS MATERIALIZED ("+makeTable(group, args)+")")
		conditions = append(conditions, "s.id IN (SELECT point_id FROM "+name+")")
		joins = append(joins, "LEFT JOIN "+name+" ON "+name+".point_id = s.id")
		term("%g * COALESCE(%s.fit, 0)", makeScore*query.Weights.VehicleMake/float64(len(plan.Makes)), name)
	}
	for _, group := range plan.Areas {
		inside := []string{"s.search_document @@ " + textQuery(group.Mention, args)}
		for _, area := range group.Areas {
			inside = append(inside, within(area, args))
		}
		conditions = append(conditions, "("+strings.Join(inside, " OR ")+")")
		term("CASE WHEN %s THEN %g ELSE 0 END", inside[0], wordScore*query.Weights.Text)
	}
	if len(plan.Categories) > 0 {
		conditions = append(conditions, "s.category = ANY("+args.add(plan.Categories)+"::text[])")
	}
	for _, word := range plan.Words {
		condition := textQuery(word, args)
		conditions = append(conditions, fmt.Sprintf(`s.id IN (
			SELECT id FROM auto_service_points WHERE is_active AND search_document @@ %[1]s
			UNION ALL
			SELECT auto_service_point_id FROM services WHERE is_active AND search_document @@ %[1]s
		)`, condition))
		// ts_rank reads the weights from right to left: D, C, B, A.
		term("%g * ts_rank('{0, 0.1, 0.6, 1}', s.search_document, %s)", wordScore*query.Weights.Text, condition)
	}
	if plan.PhoneSuffix != "" {
		conditions = append(conditions, phoneEnds(plan.PhoneSuffix, args))
	}
	if plan.Nothing {
		conditions = append(conditions, "false")
	}

	matched := "SELECT s.id FROM auto_service_points s WHERE " + strings.Join(conditions, " AND ")
	if plan.HasText() && plan.Name != "" {
		// The name is normalized text without wildcards.
		name := args.add(plan.Name)
		matched += fmt.Sprintf(`
			UNION
			SELECT s.id FROM auto_service_points s
			WHERE s.is_active AND s.search_name LIKE '%%' || %[1]s || '%%' AND ' ' || s.search_name LIKE '%% ' || %[1]s || '%%'`, name)
		term("CASE WHEN s.search_name = %[1]s THEN %[2]g WHEN ' ' || s.search_name LIKE '%% ' || %[1]s || '%%' THEN %[3]g ELSE 0 END",
			name, exactNameScore, nameScore*query.Weights.Name)
	}
	tables = append(tables, "matched AS MATERIALIZED ("+matched+")")

	if plan.CarMakeID != "" {
		term("CASE WHEN EXISTS (SELECT 1 FROM auto_service_point_tags car WHERE car.auto_service_point_id = s.id AND car.tag_id = %s::uuid) THEN %g ELSE 0 END",
			args.add(plan.CarMakeID), carMakeScore*query.Weights.VehicleMake)
	}
	distance := "0::float8"
	if query.Radius != nil {
		distance = "ST_Distance(s.location, " + point(query.Radius.Latitude, query.Radius.Longitude, args) + ")"
		weight := distanceScore
		if plan.Near {
			weight = nearScore
		}
		term("%g / (1 + %s / 3000)", weight, distance)
	}
	if plan.Cheap {
		if len(prices) > 0 {
			term("%g / (1 + LEAST(%s) / 10000.0)", cheapScore, strings.Join(prices, ", "))
			scores[len(scores)-1] = "COALESCE(" + scores[len(scores)-1] + ", 0)"
		}
		term("CASE s.price_category WHEN 'economy' THEN %g WHEN 'premium' THEN 0 ELSE %g END", cheapSegmentScore, cheapSegmentScore/2)
	}
	term("CASE WHEN %s THEN %g ELSE 0 END", openNow, openScore)
	term("CASE WHEN s.verification_status = 'verified' THEN %g ELSE 0 END", verifiedScore)
	term(`%g * (
		(COALESCE(s.phone_normalized, s.phone, '') <> '')::integer + (COALESCE(s.website, '') <> '')::integer
		+ (COALESCE(s.address, '') <> '')::integer + (COALESCE(s.description, '') <> '')::integer
		+ (COALESCE(s.image_url, '') <> '')::integer
		+ (EXISTS (SELECT 1 FROM auto_service_point_opening_hours oh WHERE oh.point_id = s.id))::integer
	)`, completeScore)

	filters := filterConditions(query, args)
	for _, hours := range plan.Hours {
		filters = append(filters, hoursConditions[hours])
	}
	where := ""
	if len(filters) > 0 {
		where = "WHERE " + strings.Join(filters, " AND ")
	}
	tables = append(tables,
		`open_now AS MATERIALIZED (
			SELECT oh.point_id
			FROM auto_service_point_opening_hours oh
			JOIN matched ON matched.id = oh.point_id
			JOIN auto_service_points s ON s.id = oh.point_id
			JOIN zones z ON z.time_zone = s.time_zone
			WHERE NOT oh.is_closed AND oh.weekday = z.weekday AND oh.local_minutes @> z.minute
		)`,
		fmt.Sprintf(`scored AS MATERIALIZED (
			SELECT s.id, (%s)::float8 AS score, %s AS distance_meters
			FROM matched
			JOIN auto_service_points s ON s.id = matched.id
			JOIN zones z ON z.time_zone = s.time_zone
			%s
			%s
		)`, strings.Join(scores, "\n\t\t\t\t+ "), distance, strings.Join(joins, "\n\t\t\t"), where),
	)
	return "WITH " + strings.Join(tables, ",\n"), args
}

// matchedOffers selects the offers of a point s that the text asked for.
func matchedOffers(plan search.Plan, args *arguments) string {
	var conditions []string
	for _, group := range plan.Works {
		conditions = append(conditions, fmt.Sprintf("offer.work_tag_id = ANY(%s::uuid[]) OR (offer.work_tag_id IS NULL AND offer.search_document @@ %s)",
			args.add(group.TagIDs), textQuery(group.Offer, args)))
	}
	for _, word := range plan.Words {
		conditions = append(conditions, "offer.search_document @@ "+textQuery(word, args))
	}
	if len(conditions) == 0 {
		return "'[]'::jsonb"
	}
	return fmt.Sprintf(`COALESCE((
		SELECT jsonb_agg(jsonb_build_object(
			'id', best.id, 'name', best.name, 'duration_minutes', best.duration_minutes,
			'price_kind', best.price_kind, 'price_minor', best.price_minor,
			'price_to_minor', best.price_to_minor, 'currency', COALESCE(best.currency, '')
		) ORDER BY best.price_minor NULLS LAST, best.name)
		FROM (
			SELECT offer.* FROM services offer
			WHERE offer.auto_service_point_id = s.id AND offer.is_active AND (%s)
			ORDER BY offer.price_minor NULLS LAST, offer.name
			LIMIT 3
		) best
	), '[]'::jsonb)`, strings.Join(conditions, " OR "))
}
