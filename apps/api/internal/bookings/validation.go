package bookings

import (
	"strings"
	"time"

	"pasat/apps/api/internal/phonenumber"
)

func (input *createBookingInput) normalize() error {
	if err := normalizeVisitTarget(&input.AutoServicePointID, &input.ServiceID, input.Comment); err != nil {
		return err
	}
	if err := validateStartOrDate(input.StartsAt, input.Date); err != nil {
		return err
	}
	return input.createCustomerInput.normalize()
}

func (input *createRequestInput) normalize() error {
	if err := normalizeVisitTarget(&input.AutoServicePointID, &input.ServiceID, input.Comment); err != nil {
		return err
	}
	if err := validateFutureInterval(input.DesiredStartsAt, input.DesiredEndsAt); err != nil {
		return err
	}
	return input.createCustomerInput.normalize()
}

// normalizeVisitTarget accepts an empty service_id for a work that is not in
// the price list; then the comment has to describe it.
func normalizeVisitTarget(pointID, serviceID *string, comment string) error {
	*pointID, *serviceID = strings.TrimSpace(*pointID), strings.TrimSpace(*serviceID)
	if !uuidPattern.MatchString(*pointID) {
		return badRequest("auto_service_point_id must be a UUID")
	}
	if *serviceID == "" {
		if strings.TrimSpace(comment) == "" {
			return badRequest("comment is required without service_id")
		}
		return nil
	}
	if !uuidPattern.MatchString(*serviceID) {
		return badRequest("service_id must be a UUID or empty")
	}
	return nil
}

func (input *createCustomerInput) normalize() error {
	input.CustomerName = strings.TrimSpace(input.CustomerName)
	input.VehicleDescription = strings.TrimSpace(input.VehicleDescription)
	input.Comment = strings.TrimSpace(input.Comment)
	if input.CustomerName == "" || textLength(input.CustomerName) > 200 {
		return badRequest("customer_name must contain between 1 and 200 characters")
	}
	phone, err := phonenumber.Normalize(input.CustomerPhone)
	if err != nil {
		return badRequest("customer_phone must use international E.164 format")
	}
	input.CustomerPhone = phone
	if textLength(input.VehicleDescription) > 500 {
		return badRequest("vehicle_description must contain at most 500 characters")
	}
	input.VehiclePlate = strings.TrimSpace(input.VehiclePlate)
	if textLength(input.VehiclePlate) > 32 {
		return badRequest("vehicle_plate must contain at most 32 characters")
	}
	if input.GarageVehicleID != nil && !uuidPattern.MatchString(*input.GarageVehicleID) {
		return badRequest("garage_vehicle_id must be a UUID or null")
	}
	if textLength(input.Comment) > 2000 {
		return badRequest("comment must contain at most 2000 characters")
	}
	return nil
}

func (input *cancelBookingInput) normalize() error {
	input.Reason = strings.TrimSpace(input.Reason)
	if textLength(input.Reason) > 2000 {
		return badRequest("reason must contain at most 2000 characters")
	}
	return validateVersion(input.Version)
}

func (input *moveBookingInput) normalize() error {
	if err := validateVersion(input.Version); err != nil {
		return err
	}
	return validateStartOrDate(input.StartsAt, input.Date)
}

func (input *extendBookingInput) normalize() error {
	if _, err := time.Parse(time.DateOnly, input.LastDay); err != nil {
		return badRequest("last_day must be a date as YYYY-MM-DD")
	}
	return validateVersion(input.Version)
}

func (input *acceptRequestInput) normalize() error {
	return validateVersion(input.Version)
}

func (input *moveRequestInput) normalize() error {
	if err := validateVersion(input.Version); err != nil {
		return err
	}
	return validateFutureInterval(input.DesiredStartsAt, input.DesiredEndsAt)
}

func (input *confirmRequestInput) normalize() error {
	if (input.StartsAt == nil) != (input.EndsAt == nil) {
		return badRequest("starts_at and ends_at must be provided together")
	}
	return validateVersion(input.Version)
}

func (input *requestDecisionInput) normalize() (err error) {
	if input.DecisionComment, err = normalizeDecisionComment(input.DecisionComment); err != nil {
		return err
	}
	return validateVersion(input.Version)
}

func (input *proposeRequestTimeInput) normalize() (err error) {
	if err := validateVersion(input.Version); err != nil {
		return err
	}
	if input.DecisionComment, err = normalizeDecisionComment(input.DecisionComment); err != nil {
		return err
	}
	return validateFutureInterval(input.StartsAt, input.EndsAt)
}

func validateFutureInterval(startsAt, endsAt time.Time) error {
	if startsAt.IsZero() || endsAt.IsZero() || !endsAt.After(startsAt) {
		return badRequest("ends_at must be later than starts_at")
	}
	return validateFutureStart(startsAt)
}

func validateFutureStart(startsAt time.Time) error {
	if !startsAt.After(time.Now()) {
		return badRequest("starts_at must be in the future")
	}
	return nil
}

// validateStartOrDate accepts either a time or a day. Whether the day is still
// open is decided by the availability of the service.
func validateStartOrDate(startsAt time.Time, date string) error {
	if date == "" {
		return validateFutureStart(startsAt)
	}
	if !startsAt.IsZero() {
		return badRequest("Send either starts_at or date")
	}
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return badRequest("date must be a date as YYYY-MM-DD")
	}
	return nil
}

func validateVersion(version int) error {
	if version < 1 {
		return badRequest("version is required")
	}
	return nil
}

func normalizeDecisionComment(value string) (string, error) {
	value = strings.TrimSpace(value)
	if textLength(value) > 2000 {
		return "", badRequest("decision_comment must contain at most 2000 characters")
	}
	return value, nil
}

func textLength(value string) int {
	return len([]rune(value))
}
