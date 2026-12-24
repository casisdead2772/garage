package openinghours

// RulesLateralJoin projects all rules in the same query as the point. The
// enclosing point table must use the alias s. Empty rule sets become [].
const RulesLateralJoin = `
		LEFT JOIN LATERAL (
			SELECT COALESCE(jsonb_agg(jsonb_build_object(
				'weekday', oh.weekday,
				'is_closed', oh.is_closed,
				'opens_at', CASE WHEN oh.opens_at IS NULL THEN NULL ELSE to_char(oh.opens_at, 'HH24:MI') END,
				'closes_at', CASE WHEN oh.closes_at IS NULL THEN NULL ELSE to_char(oh.closes_at, 'HH24:MI') END
			) ORDER BY oh.weekday, oh.opens_at), '[]'::jsonb) AS rules
			FROM auto_service_point_opening_hours oh
			WHERE oh.point_id = s.id
		) opening_hours ON true
	`
