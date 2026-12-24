package serviceprofile

import "testing"

func TestAdminCreatePointInputNormalize(t *testing.T) {
	t.Parallel()
	latitude, longitude := 53.9, 27.56
	rawHours := "  Mo-Fr 09:00-18:00  "
	input := adminCreatePointInput{
		Name: "  Test service  ", Category: " car_repair ", Address: "  Test address  ",
		Phone: "+48 501 234 567", Website: "HTTP://Example.COM:80/docs",
		Description: "  Description  ", OpeningHours: nullableString{Set: true, Value: &rawHours},
		Latitude: &latitude, Longitude: &longitude, TimeZone: " Europe/Warsaw ",
	}
	if err := input.normalize(); err != nil {
		t.Fatalf("normalize valid input: %v", err)
	}
	if input.Name != "Test service" || input.Category != "car_repair" || input.Address != "Test address" {
		t.Fatalf("required fields were not trimmed: %+v", input)
	}
	if input.City != "Город" || input.TimeZone != "Europe/Warsaw" {
		t.Fatalf("location was not normalized: %+v", input)
	}
	if input.Phone != "+48501234567" || input.Website != "http://example.com/docs" || input.Description != "Description" {
		t.Fatalf("profile fields were not normalized: %+v", input)
	}
	if input.OpeningHours.Value == nil || *input.OpeningHours.Value != "Mo-Fr 09:00-18:00" {
		t.Fatalf("opening hours were not trimmed: %+v", input.OpeningHours)
	}
}

func TestAdminCreatePointInputRejectsInvalidValues(t *testing.T) {
	t.Parallel()
	latitude, longitude := 53.9, 27.56
	valid := func() adminCreatePointInput {
		return adminCreatePointInput{
			Name: "Test", Category: "car_repair", Address: "Address",
			Latitude: &latitude, Longitude: &longitude, TimeZone: "Europe/Warsaw",
		}
	}
	tests := map[string]func(*adminCreatePointInput){
		"name":              func(input *adminCreatePointInput) { input.Name = " " },
		"category":          func(input *adminCreatePointInput) { input.Category = "unknown" },
		"address":           func(input *adminCreatePointInput) { input.Address = " " },
		"no time zone":      func(input *adminCreatePointInput) { input.TimeZone = " " },
		"time zone":         func(input *adminCreatePointInput) { input.TimeZone = "Invalid/Zone" },
		"local time zone":   func(input *adminCreatePointInput) { input.TimeZone = "Local" },
		"missing latitude":  func(input *adminCreatePointInput) { input.Latitude = nil },
		"latitude range":    func(input *adminCreatePointInput) { value := 91.0; input.Latitude = &value },
		"missing longitude": func(input *adminCreatePointInput) { input.Longitude = nil },
		"longitude range":   func(input *adminCreatePointInput) { value := 181.0; input.Longitude = &value },
		"price":             func(input *adminCreatePointInput) { input.PriceCategory = "luxury" },
		"phone":             func(input *adminCreatePointInput) { input.Phone = "123" },
		"website":           func(input *adminCreatePointInput) { input.Website = "ftp://example.com" },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			input := valid()
			change(&input)
			if err := input.normalize(); err == nil {
				t.Fatalf("invalid input unexpectedly passed: %+v", input)
			}
		})
	}
}
