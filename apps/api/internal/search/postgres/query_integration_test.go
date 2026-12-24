package postgres

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"pasat/apps/api/internal/search"
)

func TestPriceCategoryAndOpenNowPostgreSQLConditions(t *testing.T) {
	databaseURL := os.Getenv("PASAT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PASAT_TEST_DATABASE_URL to run search filter PostgreSQL scenarios")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	newPoint := func(name, timeZone string, priceCategory any, active bool, rawOpeningHours string) string {
		t.Helper()
		var pointID string
		if err := tx.QueryRow(ctx, `
			INSERT INTO auto_service_points (name, category, location, time_zone, price_category, is_active, opening_hours)
			VALUES ($1, 'car_repair', ST_SetSRID(ST_MakePoint(27.55, 53.9), 4326)::geography, $2, $3, $4, $5)
			RETURNING id::text
		`, name, timeZone, priceCategory, active, rawOpeningHours).Scan(&pointID); err != nil {
			t.Fatal(err)
		}
		return pointID
	}
	addRule := func(pointID string, weekday int, closed bool, opensAt, closesAt string) {
		t.Helper()
		var opensArg, closesArg any
		if !closed {
			opensArg, closesArg = opensAt, closesAt
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO auto_service_point_opening_hours (point_id, weekday, is_closed, opens_at, closes_at)
			VALUES ($1::uuid, $2, $3, $4::time, $5::time)
		`, pointID, weekday, closed, opensArg, closesArg); err != nil {
			t.Fatal(err)
		}
	}
	localWeekdayAndMinute := func(timeZone string) (int, int) {
		t.Helper()
		var weekday, minute int
		if err := tx.QueryRow(ctx, `
			SELECT
				EXTRACT(ISODOW FROM CURRENT_TIMESTAMP AT TIME ZONE $1)::integer - 1,
				EXTRACT(HOUR FROM CURRENT_TIMESTAMP AT TIME ZONE $1)::integer * 60
					+ EXTRACT(MINUTE FROM CURRENT_TIMESTAMP AT TIME ZONE $1)::integer
		`, timeZone).Scan(&weekday, &minute); err != nil {
			t.Fatal(err)
		}
		return weekday, minute
	}
	addFullDay := func(pointID string, weekday int) {
		t.Helper()
		addRule(pointID, weekday, false, "00:00", "00:00")
	}

	localWeekday, localMinute := localWeekdayAndMinute("UTC")
	fullDayID := newPoint("catalog-filter-full-day", "UTC", "economy", true, "")
	addFullDay(fullDayID, localWeekday)

	kiritimatiWeekday, _ := localWeekdayAndMinute("Pacific/Kiritimati")
	kiritimatiID := newPoint("catalog-filter-kiritimati-full-day", "Pacific/Kiritimati", "economy", true, "")
	addFullDay(kiritimatiID, kiritimatiWeekday)

	gmtMinus12Weekday, _ := localWeekdayAndMinute("Etc/GMT+12")
	gmtMinus12ID := newPoint("catalog-filter-gmt-minus-12-full-day", "Etc/GMT+12", "economy", true, "")
	addFullDay(gmtMinus12ID, gmtMinus12Weekday)

	newPoint("catalog-filter-raw-only", "UTC", "economy", true, "24/7")
	closedID := newPoint("catalog-filter-closed", "UTC", "economy", true, "")
	addRule(closedID, localWeekday, true, "", "")
	wrongWeekdayID := newPoint("catalog-filter-wrong-weekday", "UTC", "economy", true, "")
	addFullDay(wrongWeekdayID, (localWeekday+1)%7)
	inactiveID := newPoint("catalog-filter-inactive", "UTC", "economy", false, "")
	addFullDay(inactiveID, localWeekday)
	mediumID := newPoint("catalog-filter-medium", "UTC", "medium", true, "")
	addFullDay(mediumID, localWeekday)
	nullPriceID := newPoint("catalog-filter-null-price", "UTC", nil, true, "")
	addFullDay(nullPriceID, localWeekday)

	startBoundaryID := newPoint("catalog-filter-start-boundary", "UTC", "economy", true, "")
	addRule(startBoundaryID, localWeekday, false, catalogMinuteTime(localMinute), catalogMinuteTime((localMinute+1)%1440))
	endBoundaryID := newPoint("catalog-filter-end-boundary", "UTC", "economy", true, "")
	if localMinute == 0 {
		addRule(endBoundaryID, (localWeekday+6)%7, false, "23:59", "00:00")
	} else {
		addRule(endBoundaryID, localWeekday, false, catalogMinuteTime(localMinute-1), catalogMinuteTime(localMinute))
	}

	query := search.Query{PriceCategory: "economy", OpenNow: true}
	whereConditions, args := conditions(query, false)
	whereConditions = append(whereConditions, "s.name LIKE 'catalog-filter-%'")
	var total int
	if err := tx.QueryRow(ctx,
		"SELECT count(*) FROM auto_service_points s WHERE "+strings.Join(whereConditions, " AND "), args...,
	).Scan(&total); err != nil {
		t.Fatal(err)
	}
	listConditions, listArgs := conditions(query, true)
	listConditions = append(listConditions, "s.name LIKE 'catalog-filter-%'")
	rows, err := tx.Query(ctx,
		"SELECT s.name FROM auto_service_points s WHERE "+strings.Join(listConditions, " AND ")+" ORDER BY s.name", listArgs...,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	expected := []string{
		"catalog-filter-full-day",
		"catalog-filter-gmt-minus-12-full-day",
		"catalog-filter-kiritimati-full-day",
		"catalog-filter-start-boundary",
	}
	if !reflect.DeepEqual(names, expected) || total != len(expected) {
		t.Fatalf("filtered names/total = %#v/%d, want %#v/%d", names, total, expected, len(expected))
	}
}

func catalogMinuteTime(minute int) string {
	return fmt.Sprintf("%02d:%02d", minute/60, minute%60)
}
