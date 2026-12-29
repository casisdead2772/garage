package workreports

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func withTx(ctx context.Context, pool *pgxpool.Pool, operation string, change func(pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin %s: %w", operation, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := change(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit %s: %w", operation, err)
	}
	return nil
}

// requireMember accepts every active role. A stranger gets the same answer as
// for a missing service.
func requireMember(ctx context.Context, db querier, pointID, userID string) error {
	var isMember bool
	if err := db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM auto_service_point_memberships
			WHERE auto_service_point_id = $1::uuid AND user_id = $2::uuid AND status = 'active'
		)
	`, pointID, userID).Scan(&isMember); err != nil {
		return fmt.Errorf("check service point membership: %w", err)
	}
	if !isMember {
		return notFound("Auto service point not found")
	}
	return nil
}

const reportSelect = `
	SELECT o.id::text, o.auto_service_point_id::text, COALESCE(NULLIF(p.name_ru, ''), p.name), o.document_number,
		o.status, o.version, o.booking_id::text, o.booking_request_id::text,
		o.customer_name, o.customer_phone, o.garage_vehicle_id::text, o.vehicle_description, o.vehicle_plate,
		o.odometer_km, o.performed_on, o.recommendations, COALESCE(o.currency, ''),
		o.labor_total_minor, o.parts_total_minor, o.total_minor,
		o.completed_at, o.created_at, o.updated_at, o.client_id::text, p.time_zone
	FROM work_orders o
	JOIN auto_service_points p ON p.id = o.auto_service_point_id
`

func scanReport(row pgx.Row) (Report, error) {
	var item Report
	var performedOn time.Time
	err := row.Scan(&item.ID, &item.AutoServicePointID, &item.ServicePointName, &item.DocumentNumber,
		&item.Status, &item.Version, &item.BookingID, &item.BookingRequestID,
		&item.CustomerName, &item.CustomerPhone, &item.GarageVehicleID, &item.VehicleDescription, &item.VehiclePlate,
		&item.OdometerKm, &performedOn, &item.Recommendations, &item.Currency,
		&item.LaborTotalMinor, &item.PartsTotalMinor, &item.TotalMinor,
		&item.CompletedAt, &item.CreatedAt, &item.UpdatedAt, &item.clientID, &item.pointZone)
	item.PerformedOn = performedOn.Format(time.DateOnly)
	item.Items, item.Photos = []Item{}, []Photo{}
	return item, err
}

// loadReport reads one report without its lines; where names the parameters from $1.
func loadReport(ctx context.Context, db querier, where string, args ...any) (Report, error) {
	item, err := scanReport(db.QueryRow(ctx, reportSelect+where, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return Report{}, notFound("Work report not found")
	}
	if err != nil {
		return Report{}, fmt.Errorf("load work report: %w", err)
	}
	return item, nil
}

func listReports(ctx context.Context, db querier, where string, args ...any) ([]Report, error) {
	rows, err := db.Query(ctx, reportSelect+where, args...)
	if err != nil {
		return nil, fmt.Errorf("list work reports: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Report, error) { return scanReport(row) })
	if err != nil {
		return nil, fmt.Errorf("scan work reports: %w", err)
	}
	return items, nil
}

func loadPointReport(ctx context.Context, db querier, pointID, id string, forUpdate bool) (Report, error) {
	where := ` WHERE o.id = $1::uuid AND o.auto_service_point_id = $2::uuid`
	if forUpdate {
		where += ` FOR UPDATE OF o`
	}
	return loadReport(ctx, db, where, id, pointID)
}

// addDetails loads the lines and the photos.
func addDetails(ctx context.Context, db querier, report *Report) error {
	rows, err := db.Query(ctx, `
		SELECT id::text, kind, title, work_tag_id::text, quantity::float8, unit, unit_price_minor, total_minor,
			repeat_every_km, repeat_every_months
		FROM work_order_items WHERE work_order_id = $1::uuid ORDER BY position
	`, report.ID)
	if err != nil {
		return fmt.Errorf("list report lines: %w", err)
	}
	if report.Items, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Item, error) {
		var item Item
		err := row.Scan(&item.ID, &item.Kind, &item.Title, &item.WorkTagID, &item.Quantity, &item.Unit,
			&item.UnitPriceMinor, &item.TotalMinor, &item.RepeatEveryKm, &item.RepeatEveryMonths)
		return item, err
	}); err != nil {
		return fmt.Errorf("scan report lines: %w", err)
	}
	if rows, err = db.Query(ctx, `
		SELECT id::text, name, content_type, size_bytes, created_at, recognition_status, recognition
		FROM work_order_photos WHERE work_order_id = $1::uuid ORDER BY created_at, id
	`, report.ID); err != nil {
		return fmt.Errorf("list report photos: %w", err)
	}
	if report.Photos, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Photo, error) {
		var item Photo
		var recognition []byte
		err := row.Scan(&item.ID, &item.Name, &item.ContentType, &item.SizeBytes, &item.CreatedAt, &item.RecognitionStatus, &recognition)
		item.Recognition = recognition
		return item, err
	}); err != nil {
		return fmt.Errorf("scan report photos: %w", err)
	}
	return nil
}

// lockPoint serializes the numbers of the reports of one service.
func lockPoint(ctx context.Context, tx pgx.Tx, pointID string) error {
	if _, err := tx.Exec(ctx, `SELECT 1 FROM auto_service_points WHERE id = $1::uuid FOR NO KEY UPDATE`, pointID); err != nil {
		return fmt.Errorf("lock service of the report: %w", err)
	}
	return nil
}

// insertReport takes the next number of the service; the point must be locked.
func insertReport(ctx context.Context, tx pgx.Tx, pointID, userID, currency string, report Report) (string, error) {
	var id string
	if err := tx.QueryRow(ctx, `
		INSERT INTO work_orders (
			auto_service_point_id, document_number, booking_id, booking_request_id, client_id,
			customer_name, customer_phone, garage_vehicle_id, vehicle_description, vehicle_plate,
			performed_on, currency, created_by
		) VALUES (
			$1::uuid,
			(SELECT (COALESCE(max(document_number::bigint), 0) + 1)::text FROM work_orders
				WHERE auto_service_point_id = $1::uuid AND document_number ~ '^[0-9]{1,15}$'),
			$2::uuid, $3::uuid, $4::uuid, $5, $6, $7::uuid, $8, $9, $10::date, $11, $12::uuid
		) RETURNING id::text
	`, pointID, report.BookingID, report.BookingRequestID, report.clientID, report.CustomerName, report.CustomerPhone,
		report.GarageVehicleID, report.VehicleDescription, report.VehiclePlate, report.PerformedOn, currency, userID).Scan(&id); err != nil {
		return "", fmt.Errorf("create work report: %w", err)
	}
	return id, nil
}

// visit is the booking or the request behind a report.
type visit struct {
	Report
	status      string
	startsAt    time.Time
	workTagID   *string
	priceMinor  *int64
	serviceName string
}

func loadVisit(ctx context.Context, tx pgx.Tx, pointID string, bookingID, requestID *string) (visit, error) {
	table, timeRange, id := "bookings", "b.time_range", bookingID
	if requestID != nil {
		table, timeRange, id = "booking_requests", "COALESCE(b.agreed_time_range, b.desired_time_range)", requestID
	}
	item := visit{Report: Report{BookingID: bookingID, BookingRequestID: requestID}}
	err := tx.QueryRow(ctx, `
		SELECT b.status, lower(`+timeRange+`), b.client_id::text, b.customer_name, b.customer_phone,
			b.garage_vehicle_id::text, b.vehicle_description, b.vehicle_plate, p.time_zone,
			COALESCE(s.name, ''), s.work_tag_id::text, CASE WHEN s.price_kind = 'exact' THEN s.price_minor END
		FROM `+table+` b
		JOIN auto_service_points p ON p.id = b.auto_service_point_id
		LEFT JOIN services s ON s.id = b.service_id
		WHERE b.id = $1::uuid AND b.auto_service_point_id = $2::uuid
		FOR UPDATE OF b
	`, *id, pointID).Scan(&item.status, &item.startsAt, &item.clientID, &item.CustomerName, &item.CustomerPhone,
		&item.GarageVehicleID, &item.VehicleDescription, &item.VehiclePlate, &item.pointZone,
		&item.serviceName, &item.workTagID, &item.priceMinor)
	if errors.Is(err, pgx.ErrNoRows) {
		return visit{}, notFound("Visit not found")
	}
	if err != nil {
		return visit{}, fmt.Errorf("load visit of the report: %w", err)
	}
	return item, nil
}

func updateReport(ctx context.Context, tx pgx.Tx, report Report, input reportInput) error {
	labor, parts := input.totals()
	// The phone decides who sees a report without an account, so it stays once the client is known.
	if _, err := tx.Exec(ctx, `
		UPDATE work_orders SET
			customer_name = $2, customer_phone = CASE WHEN client_id IS NULL THEN $3 ELSE customer_phone END,
			vehicle_description = $4, vehicle_plate = $5, performed_on = $6::date, odometer_km = $7,
			recommendations = $8, labor_total_minor = $9, parts_total_minor = $10, total_minor = $9::bigint + $10::bigint,
			version = version + 1, updated_at = now()
		WHERE id = $1::uuid
	`, report.ID, input.CustomerName, input.CustomerPhone, input.VehicleDescription, input.VehiclePlate, input.PerformedOn,
		input.OdometerKm, input.Recommendations, labor, parts); err != nil {
		return fmt.Errorf("update work report: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM work_order_items WHERE work_order_id = $1::uuid`, report.ID); err != nil {
		return fmt.Errorf("replace report lines: %w", err)
	}
	return insertItems(ctx, tx, report.ID, input.Items)
}

func insertItems(ctx context.Context, tx pgx.Tx, reportID string, items []itemInput) error {
	for index, item := range items {
		if item.WorkTagID != nil {
			var isWork bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM tags WHERE id = $1::uuid AND kind = 'specialization')`, *item.WorkTagID).Scan(&isWork); err != nil {
				return fmt.Errorf("check work of the report: %w", err)
			}
			if !isWork {
				return badRequest("The chosen work does not exist")
			}
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO work_order_items (
				work_order_id, position, kind, title, work_tag_id, quantity, unit, unit_price_minor, total_minor,
				repeat_every_km, repeat_every_months
			) VALUES ($1::uuid, $2, $3, $4, $5::uuid, $6::text::numeric, $7, $8, $9, $10, $11)
		`, reportID, index+1, item.Kind, item.Title, item.WorkTagID, strconv.FormatFloat(float64(item.thousandths())/1000, 'f', 3, 64),
			item.Unit, item.UnitPriceMinor, item.totalMinor(), item.RepeatEveryKm, item.RepeatEveryMonths); err != nil {
			return fmt.Errorf("create report line: %w", err)
		}
	}
	return nil
}

// addHistory keeps every version that was sent to the client.
func addHistory(ctx context.Context, tx pgx.Tx, report Report, userID string) error {
	changes, err := json.Marshal(map[string]any{
		"performed_on": report.PerformedOn, "odometer_km": report.OdometerKm, "recommendations": report.Recommendations,
		"total_minor": report.TotalMinor, "items": report.Items,
	})
	if err != nil {
		return fmt.Errorf("encode report history: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO work_order_history (work_order_id, actor_id, version, changes)
		VALUES ($1::uuid, $2::uuid, $3, $4::jsonb)
	`, report.ID, userID, report.Version, string(changes)); err != nil {
		return fmt.Errorf("add report history: %w", err)
	}
	return nil
}

// ownedByDriver limits the report o to the client in $1. Until the client is
// known, the confirmed phone of the account finds it.
const ownedByDriver = ` o.status = 'completed' AND (o.client_id = $1::uuid OR o.client_id IS NULL AND o.customer_phone = (
	SELECT phone FROM users WHERE id = $1::uuid
))`

func garageLinks(ctx context.Context, db querier, reportIDs []string) (map[string]*GarageLink, error) {
	rows, err := db.Query(ctx, `
		SELECT e.work_order_id::text, e.id::text, e.vehicle_id::text, e.work_order_version, e.deleted_at IS NOT NULL
		FROM garage_maintenance_entries e
		JOIN garage_vehicles v ON v.id = e.vehicle_id AND v.deleted_at IS NULL
		WHERE e.work_order_id = ANY($1::uuid[])
	`, reportIDs)
	if err != nil {
		return nil, fmt.Errorf("list garage records of reports: %w", err)
	}
	links := map[string]*GarageLink{}
	var reportID string
	var link GarageLink
	if _, err := pgx.ForEachRow(rows, []any{&reportID, &link.EntryID, &link.VehicleID, &link.AcceptedVersion, &link.IsDeleted}, func() error {
		found := link
		links[reportID] = &found
		return nil
	}); err != nil {
		return nil, fmt.Errorf("scan garage records of reports: %w", err)
	}
	return links, nil
}
