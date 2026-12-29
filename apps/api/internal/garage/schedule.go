package garage

// ReminderSchedule is a subquery with the due values of every reminder. It is
// the only place that decides when a work is due. The date and the mileage are
// independent:
//   - a due value typed by the driver holds until a work is linked after it;
//   - then it is the last work plus the driver's interval, never the old due
//     value plus the interval;
//   - a last work without mileage leaves the due mileage as it was;
//   - without an interval there is nothing to wait for after the work.
//
// Nothing computed is stored, so changing, deleting or restoring a work needs
// no recalculation. Join it by reminder_id.
const ReminderSchedule = `(
	SELECT r.id AS reminder_id,
		r.vehicle_id,
		last.entry_id AS last_entry_id,
		last.performed_on AS last_performed_on,
		last.odometer_km AS last_odometer_km,
		CASE
			WHEN last.entry_id IS NULL OR (r.next_due_date IS NOT NULL AND r.due_date_set_at > last.linked_at)
				THEN r.next_due_date
			ELSE (last.performed_on + make_interval(months => r.repeat_every_months))::date
		END AS next_due_date,
		CASE
			WHEN last.entry_id IS NULL THEN r.next_due_odometer_km
			WHEN r.repeat_every_km IS NULL
				THEN CASE WHEN r.due_odometer_set_at > last.linked_at THEN r.next_due_odometer_km END
			WHEN measured.odometer_km IS NULL
				OR (r.next_due_odometer_km IS NOT NULL AND r.due_odometer_set_at > measured.linked_at)
				THEN r.next_due_odometer_km
			ELSE measured.odometer_km + r.repeat_every_km
		END AS next_due_odometer_km,
		(last.entry_id IS NOT NULL AND last.odometer_km IS NULL AND r.repeat_every_km IS NOT NULL
			AND r.due_odometer_set_at <= last.linked_at) AS needs_odometer
	FROM garage_maintenance_reminders r
	LEFT JOIN LATERAL (
		SELECT e.id AS entry_id, e.performed_on, e.odometer_km, l.linked_at
		FROM garage_entry_reminders l JOIN garage_maintenance_entries e ON e.id = l.entry_id
		WHERE l.reminder_id = r.id AND e.deleted_at IS NULL
		ORDER BY e.performed_on DESC, e.odometer_km DESC NULLS LAST, e.created_at DESC, e.id DESC
		LIMIT 1
	) last ON true
	LEFT JOIN LATERAL (
		SELECT e.odometer_km, l.linked_at
		FROM garage_entry_reminders l JOIN garage_maintenance_entries e ON e.id = l.entry_id
		WHERE l.reminder_id = r.id AND e.deleted_at IS NULL AND e.odometer_km IS NOT NULL
		ORDER BY e.performed_on DESC, e.odometer_km DESC, e.created_at DESC, e.id DESC
		LIMIT 1
	) measured ON true
)`
