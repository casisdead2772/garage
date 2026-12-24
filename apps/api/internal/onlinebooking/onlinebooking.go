// Package onlinebooking answers what a client can do at a service right now.
// The catalog, the search and the booking itself share one definition, so a
// button never promises more than the API accepts.
package onlinebooking

// Values of the online_booking field.
const (
	None    = "none"    // only a call
	Request = "request" // the client asks for a time and the service answers
	Slots   = "slots"   // the client takes a free time
	Both    = "both"
)

// Column is a SQL expression for auto_service_points with the alias s. The
// booking mode only allows something; an active member must be there to answer,
// and free time exists only within booking hours that the service has saved.
const Column = `
	CASE
		WHEN s.booking_mode = 'none' OR NOT EXISTS (
			SELECT 1 FROM auto_service_point_memberships member
			WHERE member.auto_service_point_id = s.id AND member.status = 'active'
		) THEN 'none'
		WHEN s.booking_mode = 'request' OR EXISTS (
			SELECT 1 FROM booking_resources resource
			JOIN schedules hours ON hours.booking_resource_id = resource.id
			WHERE resource.auto_service_point_id = s.id AND resource.is_active
				AND (hours.valid_until IS NULL OR hours.valid_until >= (now() AT TIME ZONE hours.time_zone)::date)
		) THEN s.booking_mode
		WHEN s.booking_mode = 'both' THEN 'request'
		ELSE 'none'
	END`

func AcceptsSlots(value string) bool { return value == Slots || value == Both }

func AcceptsRequests(value string) bool { return value == Request || value == Both }
