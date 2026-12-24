package bookings

import (
	"strings"
	"testing"
	"time"
)

func TestCreateBookingInputNormalize(t *testing.T) {
	input := createBookingInput{
		SlotID:    "123e4567-e89b-42d3-a456-426614174000",
		ServiceID: "123e4567-e89b-42d3-a456-426614174001",
		createCustomerInput: createCustomerInput{
			CustomerName:       "  Иван Иванов  ",
			CustomerPhone:      " 00 48 501 112 233 ",
			VehicleDescription: "  Volkswagen Passat B3  ",
			Comment:            "  Позвонить заранее  ",
		},
	}
	if err := input.normalize(); err != nil {
		t.Fatal(err)
	}
	if input.CustomerName != "Иван Иванов" || input.CustomerPhone != "+48501112233" {
		t.Fatalf("unexpected normalized customer: %#v", input.createCustomerInput)
	}
	if input.VehicleDescription != "Volkswagen Passat B3" || input.Comment != "Позвонить заранее" {
		t.Fatalf("optional fields were not trimmed: %#v", input.createCustomerInput)
	}
}

func TestCreateInputValidation(t *testing.T) {
	validCustomer := createCustomerInput{CustomerName: "Иван", CustomerPhone: "+48501112233"}
	tests := []struct {
		name  string
		input createBookingInput
	}{
		{name: "invalid slot", input: createBookingInput{SlotID: "bad", ServiceID: "123e4567-e89b-42d3-a456-426614174001", createCustomerInput: validCustomer}},
		{name: "missing name", input: createBookingInput{SlotID: "123e4567-e89b-42d3-a456-426614174000", ServiceID: "123e4567-e89b-42d3-a456-426614174001", createCustomerInput: createCustomerInput{CustomerPhone: "+48501112233"}}},
		{name: "invalid phone", input: createBookingInput{SlotID: "123e4567-e89b-42d3-a456-426614174000", ServiceID: "123e4567-e89b-42d3-a456-426614174001", createCustomerInput: createCustomerInput{CustomerName: "Иван", CustomerPhone: "501112233"}}},
		{name: "long comment", input: createBookingInput{SlotID: "123e4567-e89b-42d3-a456-426614174000", ServiceID: "123e4567-e89b-42d3-a456-426614174001", createCustomerInput: createCustomerInput{CustomerName: "Иван", CustomerPhone: "+48501112233", Comment: strings.Repeat("я", 2001)}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.input.normalize(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestCreateRequestInputValidatesDesiredInterval(t *testing.T) {
	input := createRequestInput{
		AutoServicePointID: "123e4567-e89b-42d3-a456-426614174000",
		ServiceID:          "123e4567-e89b-42d3-a456-426614174001",
		DesiredStartsAt:    time.Now().Add(time.Hour),
		DesiredEndsAt:      time.Now().Add(30 * time.Minute),
		createCustomerInput: createCustomerInput{
			CustomerName: "Иван", CustomerPhone: "+48501112233",
		},
	}
	if err := input.normalize(); err == nil {
		t.Fatal("expected inverted desired interval to be rejected")
	}
}

func TestNormalizeLocalPhone(t *testing.T) {
	tests := map[string]string{
		"+48501112233":         "+48501112233",
		"+48 501 112 233":      "+48501112233",
		"0048.501.112.233":     "+48501112233",
		"  +1 202 555 01 23  ": "+12025550123",
	}
	for raw, expected := range tests {
		actual, err := normalizeLocalPhone(raw)
		if err != nil || actual != expected {
			t.Errorf("normalizeLocalPhone(%q) = %q, %v; want %q", raw, actual, err, expected)
		}
	}
	for _, raw := range []string{"", "501112233", "+0123456789", strings.Repeat("1", 65)} {
		if _, err := normalizeLocalPhone(raw); err == nil {
			t.Errorf("normalizeLocalPhone(%q) unexpectedly succeeded", raw)
		}
	}
}
