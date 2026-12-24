package bookings

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

var localPhonePattern = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
var localPhoneFormatting = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "")

func (input *createBookingInput) normalize() error {
	input.SlotID = strings.TrimSpace(input.SlotID)
	input.ServiceID = strings.TrimSpace(input.ServiceID)
	if !uuidPattern.MatchString(input.SlotID) || !uuidPattern.MatchString(input.ServiceID) {
		return badRequest("slot_id and service_id must be UUIDs")
	}
	return input.createCustomerInput.normalize()
}

func (input *createRequestInput) normalize() error {
	input.AutoServicePointID = strings.TrimSpace(input.AutoServicePointID)
	input.ServiceID = strings.TrimSpace(input.ServiceID)
	if !uuidPattern.MatchString(input.AutoServicePointID) || !uuidPattern.MatchString(input.ServiceID) {
		return badRequest("auto_service_point_id and service_id must be UUIDs")
	}
	if err := validateFutureInterval(input.DesiredStartsAt, input.DesiredEndsAt); err != nil {
		return err
	}
	return input.createCustomerInput.normalize()
}

func (input *createCustomerInput) normalize() error {
	input.CustomerName = strings.TrimSpace(input.CustomerName)
	input.VehicleDescription = strings.TrimSpace(input.VehicleDescription)
	input.Comment = strings.TrimSpace(input.Comment)
	if input.CustomerName == "" || textLength(input.CustomerName) > 200 {
		return badRequest("customer_name must contain between 1 and 200 characters")
	}
	phone, err := normalizeLocalPhone(input.CustomerPhone)
	if err != nil {
		return badRequest("customer_phone must use international E.164 format")
	}
	input.CustomerPhone = phone
	if textLength(input.VehicleDescription) > 500 {
		return badRequest("vehicle_description must contain at most 500 characters")
	}
	if textLength(input.Comment) > 2000 {
		return badRequest("comment must contain at most 2000 characters")
	}
	return nil
}

func normalizeLocalPhone(raw string) (string, error) {
	if textLength(raw) > 64 {
		return "", fmt.Errorf("phone is too long")
	}
	value := localPhoneFormatting.Replace(strings.TrimSpace(raw))
	if strings.HasPrefix(value, "00") {
		value = "+" + value[2:]
	}
	if !localPhonePattern.MatchString(value) {
		return "", fmt.Errorf("phone is not E.164")
	}
	return value, nil
}

func validateFutureInterval(startsAt, endsAt time.Time) error {
	if startsAt.IsZero() || endsAt.IsZero() || !endsAt.After(startsAt) {
		return badRequest("ends_at must be later than starts_at")
	}
	if !startsAt.After(time.Now()) {
		return badRequest("starts_at must be in the future")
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
