package workreports

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"pasat/apps/api/internal/bookings"
	"pasat/apps/api/internal/garage"
	"pasat/apps/api/internal/notifications"
	"pasat/apps/api/internal/privatefiles"
)

const (
	maxPhotos   = 10
	recentLimit = 200
)

type service struct {
	pool       *pgxpool.Pool
	currency   string
	files      privatefiles.Store
	recognizer ReportRecognizer
}

func (s service) serviceReport(ctx context.Context, report Report) (ServiceReport, error) {
	result := ServiceReport{Report: report}
	if s.recognizer != nil {
		result.Recognition = s.recognizer.Kind()
	}
	return result, addDetails(ctx, s.pool, &result.Report)
}

func (s service) list(ctx context.Context, userID, pointID string) ([]Report, error) {
	if err := requireMember(ctx, s.pool, pointID, userID); err != nil {
		return nil, err
	}
	return listReports(ctx, s.pool, ` WHERE o.auto_service_point_id = $1::uuid ORDER BY o.created_at DESC, o.id LIMIT $2`, pointID, recentLimit)
}

func (s service) get(ctx context.Context, userID, pointID, id string) (ServiceReport, error) {
	if err := requireMember(ctx, s.pool, pointID, userID); err != nil {
		return ServiceReport{}, err
	}
	report, err := loadPointReport(ctx, s.pool, pointID, id, false)
	if err != nil {
		return ServiceReport{}, err
	}
	return s.serviceReport(ctx, report)
}

// open returns the report of a visit and creates it when there is none, so two
// members who press the button get the same one.
func (s service) open(ctx context.Context, userID, pointID string, input createInput) (ServiceReport, error) {
	var id string
	err := withTx(ctx, s.pool, "open work report", func(tx pgx.Tx) error {
		if err := requireMember(ctx, tx, pointID, userID); err != nil {
			return err
		}
		if err := lockPoint(ctx, tx, pointID); err != nil {
			return err
		}
		var err error
		if input.BookingID == "" && input.BookingRequestID == "" {
			id, err = s.openWithoutVisit(ctx, tx, userID, pointID, input.customerInput)
		} else {
			id, err = s.openForVisit(ctx, tx, userID, pointID, optional(input.BookingID), optional(input.BookingRequestID))
		}
		return err
	})
	if err != nil {
		return ServiceReport{}, err
	}
	return s.get(ctx, userID, pointID, id)
}

func (s service) openWithoutVisit(ctx context.Context, tx pgx.Tx, userID, pointID string, customer customerInput) (string, error) {
	report := Report{
		CustomerName: customer.CustomerName, CustomerPhone: customer.CustomerPhone,
		VehicleDescription: customer.VehicleDescription, VehiclePlate: customer.VehiclePlate,
	}
	if err := tx.QueryRow(ctx, `
		SELECT (now() AT TIME ZONE time_zone)::date::text FROM auto_service_points WHERE id = $1::uuid
	`, pointID).Scan(&report.PerformedOn); err != nil {
		return "", fmt.Errorf("load date of the service: %w", err)
	}
	return insertReport(ctx, tx, pointID, userID, s.currency, report)
}

func (s service) openForVisit(ctx context.Context, tx pgx.Tx, userID, pointID string, bookingID, requestID *string) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `
		SELECT id::text FROM work_orders
		WHERE auto_service_point_id = $1::uuid AND (booking_id = $2::uuid OR booking_request_id = $3::uuid)
	`, pointID, bookingID, requestID).Scan(&id)
	if err == nil || !errors.Is(err, pgx.ErrNoRows) {
		return id, err
	}
	item, err := loadVisit(ctx, tx, pointID, bookingID, requestID)
	if err != nil {
		return "", err
	}
	if item.status != "confirmed" && item.status != statusCompleted {
		return "", conflict("A report needs a confirmed visit")
	}
	today, err := localDate(time.Now(), item.pointZone)
	if err != nil {
		return "", err
	}
	if item.PerformedOn, err = localDate(item.startsAt, item.pointZone); err != nil {
		return "", err
	}
	if item.PerformedOn > today {
		return "", conflict("The day of the visit has not come yet")
	}
	if id, err = insertReport(ctx, tx, pointID, userID, s.currency, item.Report); err != nil || item.serviceName == "" {
		return id, err
	}
	// The booked work is ready, so the member adds only the price and the mileage.
	line := itemInput{Kind: kindLabor, Title: item.serviceName, WorkTagID: item.workTagID, Quantity: 1, Unit: "шт"}
	if item.priceMinor != nil {
		line.UnitPriceMinor = *item.priceMinor
	}
	if err := insertItems(ctx, tx, id, []itemInput{line}); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE work_orders SET labor_total_minor = $2, total_minor = $2 WHERE id = $1::uuid
	`, id, line.totalMinor()); err != nil {
		return "", fmt.Errorf("set total of the new report: %w", err)
	}
	return id, nil
}

func (s service) save(ctx context.Context, userID, pointID, id string, input reportInput) (ServiceReport, error) {
	return s.change(ctx, userID, pointID, id, "save work report", func(tx pgx.Tx, report Report) error {
		if report.Status != statusDraft {
			return conflict("The report has been sent; send a correction instead")
		}
		return store(ctx, tx, report, input)
	})
}

// send stores the report and passes it to the client. The first time it also
// completes the visit; later calls are corrections.
func (s service) send(ctx context.Context, userID, pointID, id string, input reportInput) (ServiceReport, error) {
	if len(input.Items) == 0 {
		return ServiceReport{}, badRequest("The report needs at least one line")
	}
	if labor, parts := input.totals(); input.TotalMinor != labor+parts {
		return ServiceReport{}, badRequest("total_minor does not match the lines")
	}
	return s.change(ctx, userID, pointID, id, "send work report", func(tx pgx.Tx, report Report) error {
		today, err := localDate(time.Now(), report.pointZone)
		if err != nil {
			return err
		}
		if input.PerformedOn > today {
			return badRequest("performed_on cannot be in the future")
		}
		if err := store(ctx, tx, report, input); err != nil {
			return err
		}
		isFirst := report.Status == statusDraft
		if isFirst {
			if err := completeVisit(ctx, tx, report, userID); err != nil {
				return err
			}
		}
		sent, err := loadPointReport(ctx, tx, pointID, id, false)
		if err != nil {
			return err
		}
		if err := addDetails(ctx, tx, &sent); err != nil {
			return err
		}
		if err := addHistory(ctx, tx, sent, userID); err != nil {
			return err
		}
		return notifications.AddReportReady(ctx, tx, id, sent.Version, !isFirst)
	})
}

// change locks the report; every change of it goes through here.
func (s service) change(ctx context.Context, userID, pointID, id, operation string, apply func(pgx.Tx, Report) error) (ServiceReport, error) {
	err := withTx(ctx, s.pool, operation, func(tx pgx.Tx) error {
		if err := requireMember(ctx, tx, pointID, userID); err != nil {
			return err
		}
		report, err := loadPointReport(ctx, tx, pointID, id, true)
		if err != nil {
			return err
		}
		return apply(tx, report)
	})
	if err != nil {
		return ServiceReport{}, err
	}
	return s.get(ctx, userID, pointID, id)
}

func store(ctx context.Context, tx pgx.Tx, report Report, input reportInput) error {
	if report.Version != input.Version {
		return conflict("The report was changed; refresh and try again")
	}
	return updateReport(ctx, tx, report, input)
}

func completeVisit(ctx context.Context, tx pgx.Tx, report Report, userID string) error {
	if _, err := tx.Exec(ctx, `
		UPDATE work_orders SET status = 'completed', completed_at = now() WHERE id = $1::uuid
	`, report.ID); err != nil {
		return fmt.Errorf("complete work report: %w", err)
	}
	if report.BookingID != nil || report.BookingRequestID != nil {
		item, err := loadVisit(ctx, tx, report.AutoServicePointID, report.BookingID, report.BookingRequestID)
		if err != nil {
			return err
		}
		switch item.status {
		case statusCompleted: // finished before reports existed
		case "confirmed":
			record, id := bookings.BookedByBooking, report.BookingID
			if report.BookingRequestID != nil {
				record, id = bookings.BookedByRequest, report.BookingRequestID
			}
			if err := bookings.CompleteVisit(ctx, tx, record, *id, userID); err != nil {
				return err
			}
		default:
			return conflict("The visit is not confirmed any more")
		}
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO visits (auto_service_point_id, booking_id, booking_request_id, work_order_id, client_id, completed_at)
		SELECT auto_service_point_id, booking_id, booking_request_id, id, client_id, completed_at
		FROM work_orders WHERE id = $1::uuid
	`, report.ID); err != nil {
		return fmt.Errorf("record visit: %w", err)
	}
	return nil
}

// deleteDraft is for a report opened by mistake; a sent one stays.
func (s service) deleteDraft(ctx context.Context, userID, pointID, id string) error {
	var keys []string
	err := withTx(ctx, s.pool, "delete work report", func(tx pgx.Tx) error {
		if err := requireMember(ctx, tx, pointID, userID); err != nil {
			return err
		}
		report, err := loadPointReport(ctx, tx, pointID, id, true)
		if err != nil {
			return err
		}
		if report.Status != statusDraft {
			return conflict("A sent report cannot be deleted")
		}
		rows, err := tx.Query(ctx, `SELECT storage_key FROM work_order_photos WHERE work_order_id = $1::uuid`, id)
		if err != nil {
			return fmt.Errorf("list files of the report: %w", err)
		}
		if keys, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return fmt.Errorf("scan files of the report: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM work_orders WHERE id = $1::uuid`, id); err != nil {
			return fmt.Errorf("delete work report: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.files.Remove(keys...)
}

func (s service) addPhoto(ctx context.Context, userID, pointID, id string, file privatefiles.File) (Photo, error) {
	photo := Photo{Name: file.Name, ContentType: file.ContentType, SizeBytes: int64(len(file.Data)), RecognitionStatus: "none"}
	key := ""
	err := withTx(ctx, s.pool, "add report photo", func(tx pgx.Tx) error {
		if err := requireMember(ctx, tx, pointID, userID); err != nil {
			return err
		}
		if _, err := loadPointReport(ctx, tx, pointID, id, true); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM work_order_photos WHERE work_order_id = $1::uuid`, id).Scan(&count); err != nil {
			return fmt.Errorf("count report photos: %w", err)
		}
		if count >= maxPhotos {
			return conflict("At most 10 photos are allowed")
		}
		var err error
		if key, err = s.files.Save(file.Data); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO work_order_photos (work_order_id, storage_key, name, content_type, size_bytes)
			VALUES ($1::uuid, $2, $3, $4, $5) RETURNING id::text, created_at
		`, id, key, photo.Name, photo.ContentType, photo.SizeBytes).Scan(&photo.ID, &photo.CreatedAt); err != nil {
			return fmt.Errorf("create report photo: %w", err)
		}
		return nil
	})
	if err != nil && key != "" {
		err = errors.Join(err, s.files.Remove(key))
	}
	return photo, err
}

func (s service) deletePhoto(ctx context.Context, userID, pointID, id, photoID string) error {
	if err := requireMember(ctx, s.pool, pointID, userID); err != nil {
		return err
	}
	var key string
	err := s.pool.QueryRow(ctx, `
		DELETE FROM work_order_photos f USING work_orders o
		WHERE f.id = $1::uuid AND o.id = f.work_order_id AND o.id = $2::uuid AND o.auto_service_point_id = $3::uuid
		RETURNING f.storage_key
	`, photoID, id, pointID).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("Photo not found")
	}
	if err != nil {
		return fmt.Errorf("delete report photo: %w", err)
	}
	return s.files.Remove(key)
}

// readPhoto expects that the caller has checked access to the report.
func (s service) readPhoto(ctx context.Context, reportID, photoID string) (privatefiles.File, error) {
	var file privatefiles.File
	var key string
	err := s.pool.QueryRow(ctx, `
		SELECT name, content_type, storage_key FROM work_order_photos WHERE id = $1::uuid AND work_order_id = $2::uuid
	`, photoID, reportID).Scan(&file.Name, &file.ContentType, &key)
	if errors.Is(err, pgx.ErrNoRows) {
		return file, notFound("Photo not found")
	}
	if err != nil {
		return file, fmt.Errorf("load report photo: %w", err)
	}
	if file.Data, err = s.files.Read(key); err != nil {
		return file, fmt.Errorf("read report photo: %w", err)
	}
	return file, nil
}

// recognize stores the result next to the photo and changes nothing in the report.
func (s service) recognize(ctx context.Context, userID, pointID, id, photoID string) (Recognition, error) {
	if err := requireMember(ctx, s.pool, pointID, userID); err != nil {
		return Recognition{}, err
	}
	if s.recognizer == nil {
		return Recognition{}, echo.NewHTTPError(http.StatusServiceUnavailable, "Recognition is not available")
	}
	if _, err := loadPointReport(ctx, s.pool, pointID, id, false); err != nil {
		return Recognition{}, err
	}
	file, err := s.readPhoto(ctx, id, photoID)
	if err != nil {
		return Recognition{}, err
	}
	result, err := s.recognizer.Recognize(ctx, file)
	if err != nil {
		return Recognition{}, fmt.Errorf("recognize report photo: %w", err)
	}
	result.review()
	for index := range result.Lines {
		if line := &result.Lines[index]; line.Kind == kindLabor {
			if line.WorkTagID, err = garage.MatchWorkTag(ctx, s.pool, line.Title); err != nil {
				return Recognition{}, err
			}
		}
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return Recognition{}, fmt.Errorf("encode recognition: %w", err)
	}
	if _, err := s.pool.Exec(ctx, `
		UPDATE work_order_photos SET recognition_status = $2, recognition = $3::jsonb WHERE id = $1::uuid
	`, photoID, result.Status, string(encoded)); err != nil {
		return Recognition{}, fmt.Errorf("store recognition: %w", err)
	}
	return result, nil
}

func localDate(at time.Time, zone string) (string, error) {
	location, err := time.LoadLocation(zone)
	if err != nil {
		return "", fmt.Errorf("unknown service time zone: %w", err)
	}
	return at.In(location).Format(time.DateOnly), nil
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// forDriver removes what only the service needs.
func forDriver(report Report, link *GarageLink) DriverReport {
	report.Photos = slices.Clone(report.Photos)
	for index := range report.Photos {
		report.Photos[index].RecognitionStatus, report.Photos[index].Recognition = "", nil
	}
	return DriverReport{Report: report, Garage: link}
}
