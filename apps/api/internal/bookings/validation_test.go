package bookings

import (
	"strings"
	"testing"
	"time"
)

func TestCreateBookingInputNormalize(t *testing.T) {
	input := createBookingInput{
		AutoServicePointID: "123e4567-e89b-42d3-a456-426614174000",
		StartsAt:           time.Now().Add(time.Hour),
		ServiceID:          "123e4567-e89b-42d3-a456-426614174001",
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
	later := time.Now().Add(time.Hour)
	tests := []struct {
		name  string
		input createBookingInput
	}{
		{name: "past start", input: createBookingInput{AutoServicePointID: "123e4567-e89b-42d3-a456-426614174000", StartsAt: later.Add(-2 * time.Hour), ServiceID: "123e4567-e89b-42d3-a456-426614174001", createCustomerInput: validCustomer}},
		{name: "another work without a comment", input: createBookingInput{AutoServicePointID: "123e4567-e89b-42d3-a456-426614174000", StartsAt: later, createCustomerInput: validCustomer}},
		{name: "invalid point", input: createBookingInput{AutoServicePointID: "bad", StartsAt: later, ServiceID: "123e4567-e89b-42d3-a456-426614174001", createCustomerInput: validCustomer}},
		{name: "missing name", input: createBookingInput{AutoServicePointID: "123e4567-e89b-42d3-a456-426614174000", StartsAt: later, ServiceID: "123e4567-e89b-42d3-a456-426614174001", createCustomerInput: createCustomerInput{CustomerPhone: "+48501112233"}}},
		{name: "invalid phone", input: createBookingInput{AutoServicePointID: "123e4567-e89b-42d3-a456-426614174000", StartsAt: later, ServiceID: "123e4567-e89b-42d3-a456-426614174001", createCustomerInput: createCustomerInput{CustomerName: "Иван", CustomerPhone: "501112233"}}},
		{name: "long comment", input: createBookingInput{AutoServicePointID: "123e4567-e89b-42d3-a456-426614174000", StartsAt: later, ServiceID: "123e4567-e89b-42d3-a456-426614174001", createCustomerInput: createCustomerInput{CustomerName: "Иван", CustomerPhone: "+48501112233", Comment: strings.Repeat("я", 2001)}}},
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

func TestVehicleInputValidation(t *testing.T) {
	badID := "my-car"
	for name, change := range map[string]func(*createCustomerInput){
		"vehicle id": func(input *createCustomerInput) { input.GarageVehicleID = &badID },
		"plate":      func(input *createCustomerInput) { input.VehiclePlate = strings.Repeat("W", 33) },
	} {
		t.Run(name, func(t *testing.T) {
			input := createCustomerInput{CustomerName: "Иван", CustomerPhone: "+48501112233"}
			change(&input)
			if err := input.normalize(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestChangesRequireVersion(t *testing.T) {
	later := time.Now().Add(time.Hour)
	for name, input := range map[string]interface{ normalize() error }{
		"cancel":  &cancelBookingInput{Reason: "Планы"},
		"move":    &moveBookingInput{StartsAt: later},
		"accept":  &acceptRequestInput{},
		"confirm": &confirmRequestInput{},
		"decide":  &requestDecisionInput{},
		"propose": &proposeRequestTimeInput{StartsAt: later, EndsAt: later.Add(time.Hour)},
		"reopen":  &moveRequestInput{DesiredStartsAt: later, DesiredEndsAt: later.Add(time.Hour)},
	} {
		t.Run(name, func(t *testing.T) {
			if err := input.normalize(); err == nil {
				t.Fatal("a change without a version must be refused")
			}
		})
	}
}

func TestCustomerPhoneIsNormalized(t *testing.T) {
	tests := map[string]string{
		"+48501112233":         "+48501112233",
		"+48 501 112 233":      "+48501112233",
		"0048.501.112.233":     "+48501112233",
		"  +1 202 555 01 23  ": "+12025550123",
	}
	for raw, expected := range tests {
		input := createCustomerInput{CustomerName: "Anna", CustomerPhone: raw}
		if err := input.normalize(); err != nil || input.CustomerPhone != expected {
			t.Errorf("phone %q became %q, %v; want %q", raw, input.CustomerPhone, err, expected)
		}
	}
	for _, raw := range []string{"", "501112233", "+0123456789", strings.Repeat("1", 65)} {
		input := createCustomerInput{CustomerName: "Anna", CustomerPhone: raw}
		if err := input.normalize(); err == nil {
			t.Errorf("phone %q was accepted", raw)
		}
	}
}
