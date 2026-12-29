package workreports

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"pasat/apps/api/internal/garage"
)

func (s service) listMine(ctx context.Context, userID string) ([]DriverReport, error) {
	reports, err := listReports(ctx, s.pool, ` WHERE `+ownedByDriver+` ORDER BY o.completed_at DESC, o.id LIMIT $2`, userID, recentLimit)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(reports))
	for _, report := range reports {
		ids = append(ids, report.ID)
	}
	links, err := garageLinks(ctx, s.pool, ids)
	if err != nil {
		return nil, err
	}
	items := make([]DriverReport, 0, len(reports))
	for _, report := range reports {
		items = append(items, forDriver(report, links[report.ID]))
	}
	return items, nil
}

func (s service) getMine(ctx context.Context, userID, id string) (DriverReport, error) {
	report, err := loadReport(ctx, s.pool, ` WHERE o.id = $2::uuid AND `+ownedByDriver, userID, id)
	if err != nil {
		return DriverReport{}, err
	}
	if err := addDetails(ctx, s.pool, &report); err != nil {
		return DriverReport{}, err
	}
	links, err := garageLinks(ctx, s.pool, []string{id})
	if err != nil {
		return DriverReport{}, err
	}
	return forDriver(report, links[id]), nil
}

// accept adds the report to the garage or updates the record that it already
// has there, so repeating it and accepting a correction leave one record.
func (s service) accept(ctx context.Context, userID, id string, input acceptInput) (AcceptedReport, error) {
	result := AcceptedReport{VehicleID: input.VehicleID, Moved: []MovedReminder{}, Unmatched: []UnmatchedWork{}}
	err := withTx(ctx, s.pool, "accept work report", func(tx pgx.Tx) error {
		report, err := loadReport(ctx, tx, ` WHERE o.id = $2::uuid AND `+ownedByDriver+` FOR UPDATE OF o`, userID, id)
		if err != nil {
			return err
		}
		if report.Version != input.Version {
			return conflict("The report was changed; refresh and try again")
		}
		if err := addDetails(ctx, tx, &report); err != nil {
			return err
		}
		entryID, err := reviveEntry(ctx, tx, id, input.VehicleID)
		if err != nil {
			return err
		}
		works, lines, err := reportWorks(ctx, tx, report, input.Reminders)
		if err != nil {
			return err
		}
		recorded, err := garage.RecordWork(ctx, tx, completedWork(userID, input.VehicleID, entryID, report, works))
		if err != nil {
			return err
		}
		result.EntryID = recorded.EntryID
		for _, moved := range recorded.Moved {
			result.Moved = append(result.Moved, MovedReminder(moved))
		}
		for _, unmatched := range recorded.Unmatched {
			line, work := lines[unmatched.Index], works[unmatched.Index]
			candidates, err := reminderTitles(ctx, tx, unmatched.CandidateIDs)
			if err != nil {
				return err
			}
			result.Unmatched = append(result.Unmatched, UnmatchedWork{
				ItemID: line.ID, Title: line.Title, WorkTagID: line.WorkTagID,
				RepeatEveryKm: work.SuggestedEveryKm, RepeatEveryMonths: work.SuggestedEveryMonths, Candidates: candidates,
			})
		}
		// From now on the report belongs to the account and not to a phone number.
		if _, err := tx.Exec(ctx, `UPDATE work_orders SET client_id = $2::uuid WHERE id = $1::uuid AND client_id IS NULL`, id, userID); err != nil {
			return fmt.Errorf("link report to the client: %w", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE visits SET client_id = $2::uuid WHERE work_order_id = $1::uuid AND client_id IS NULL`, id, userID); err != nil {
			return fmt.Errorf("link visit to the client: %w", err)
		}
		return nil
	})
	return result, err
}

// reviveEntry returns the record that the report already has in the garage and
// restores it when the driver had deleted it. A record of a deleted car is let
// go: it comes back only together with the car, as a record of the driver.
func reviveEntry(ctx context.Context, tx pgx.Tx, reportID, vehicleID string) (string, error) {
	var entryID, entryVehicleID string
	var isVehicleDeleted bool
	err := tx.QueryRow(ctx, `
		SELECT e.id::text, e.vehicle_id::text, v.deleted_at IS NOT NULL
		FROM garage_maintenance_entries e JOIN garage_vehicles v ON v.id = e.vehicle_id
		WHERE e.work_order_id = $1::uuid
	`, reportID).Scan(&entryID, &entryVehicleID, &isVehicleDeleted)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("find garage record of the report: %w", err)
	}
	if isVehicleDeleted {
		if _, err := tx.Exec(ctx, `
			UPDATE garage_maintenance_entries SET work_order_id = NULL, work_order_version = NULL WHERE id = $1::uuid
		`, entryID); err != nil {
			return "", fmt.Errorf("detach record of a deleted car: %w", err)
		}
		return "", nil
	}
	if !strings.EqualFold(entryVehicleID, vehicleID) {
		return "", conflict("The report is already added to another car")
	}
	if _, err := tx.Exec(ctx, `
		UPDATE garage_maintenance_entries SET deleted_at = NULL WHERE id = $1::uuid AND deleted_at IS NOT NULL
	`, entryID); err != nil {
		return "", fmt.Errorf("restore garage record: %w", err)
	}
	return entryID, nil
}

// reportWorks lists the works that may move reminders, with the lines they come
// from. The interval of the service is stronger than the usual one of the work;
// the driver's own interval, stronger than both, is applied by the garage.
func reportWorks(ctx context.Context, tx pgx.Tx, report Report, choices []reminderChoice) ([]garage.WorkItem, []Item, error) {
	var works []garage.WorkItem
	var lines []Item
	for _, line := range report.Items {
		if line.Kind != kindLabor {
			continue
		}
		work := garage.WorkItem{WorkTagID: line.WorkTagID, SuggestedEveryKm: line.RepeatEveryKm, SuggestedEveryMonths: line.RepeatEveryMonths}
		if line.WorkTagID != nil && line.RepeatEveryKm == nil && line.RepeatEveryMonths == nil {
			if err := tx.QueryRow(ctx, `
				SELECT default_interval_km, default_interval_months FROM tags WHERE id = $1::uuid
			`, *line.WorkTagID).Scan(&work.SuggestedEveryKm, &work.SuggestedEveryMonths); err != nil {
				return nil, nil, fmt.Errorf("load usual interval of the work: %w", err)
			}
		}
		for _, choice := range choices {
			if strings.EqualFold(choice.ItemID, line.ID) {
				work.ReminderID = &choice.ReminderID
			}
		}
		works, lines = append(works, work), append(lines, line)
	}
	return works, lines, nil
}

func completedWork(userID, vehicleID, entryID string, report Report, works []garage.WorkItem) garage.CompletedWork {
	var labor, parts []string
	var tagID *string
	for _, line := range report.Items {
		if line.Kind == kindPart {
			parts = append(parts, line.Title)
			continue
		}
		labor = append(labor, line.Title)
		if tagID == nil {
			tagID = line.WorkTagID
		}
	}
	title := strings.Join(labor, ", ")
	if title == "" {
		title = strings.Join(parts, ", ")
	}
	notes := []string{report.ServicePointName}
	if len(parts) > 0 && len(labor) > 0 {
		notes = append(notes, "Запчасти: "+strings.Join(parts, ", "))
	}
	if report.Recommendations != "" {
		notes = append(notes, "Рекомендации: "+report.Recommendations)
	}
	return garage.CompletedWork{
		UserID: userID, VehicleID: vehicleID, EntryID: entryID, Title: cut(title, 200), WorkTagID: tagID,
		PerformedOn: report.PerformedOn, OdometerKm: report.OdometerKm, CostMinor: &report.TotalMinor, Currency: report.Currency,
		Notes: cut(strings.Join(notes, "\n"), 10000), WorkOrderID: &report.ID, WorkOrderVersion: &report.Version, Works: works,
	}
}

func cut(value string, limit int) string {
	if runes := []rune(value); len(runes) > limit {
		return string(runes[:limit-1]) + "…"
	}
	return value
}

func reminderTitles(ctx context.Context, tx pgx.Tx, ids []string) ([]ReminderCandidate, error) {
	rows, err := tx.Query(ctx, `
		SELECT id::text, title FROM garage_maintenance_reminders WHERE id = ANY($1::uuid[]) ORDER BY created_at, id
	`, ids)
	if err != nil {
		return nil, fmt.Errorf("list reminders to choose from: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[ReminderCandidate])
	if err != nil {
		return nil, fmt.Errorf("scan reminders to choose from: %w", err)
	}
	if items == nil {
		items = []ReminderCandidate{}
	}
	return items, nil
}
