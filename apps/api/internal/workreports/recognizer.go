package workreports

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"pasat/apps/api/internal/privatefiles"
)

// A field with a lower confidence is shown to the member as uncertain.
const certainFrom = 0.8

const (
	recognizedComplete   = "complete"
	recognizedPartial    = "partial"
	recognizedUnreadable = "unreadable"
)

// Recognition is what was read from a photo. It is only a draft: a member
// checks it and sends the report. Texts from the photo are data and are never
// interpreted.
type Recognition struct {
	Status          string           `json:"status"`
	Lines           []RecognizedLine `json:"lines"`
	TotalMinor      *int64           `json:"total_minor"`
	Currency        string           `json:"currency"`
	OdometerKm      *int             `json:"odometer_km"`
	Recommendations string           `json:"recommendations"`
	// Confidence of the fields outside the lines, from 0 to 1.
	Confidence map[string]float64 `json:"confidence"`
	// Uncertain names the fields that need attention. "total" is there also when
	// the lines do not add up to the total.
	Uncertain []string `json:"uncertain"`
}

type RecognizedLine struct {
	Kind           string  `json:"kind"`
	Title          string  `json:"title"`
	WorkTagID      *string `json:"work_tag_id"`
	Quantity       float64 `json:"quantity"`
	Unit           string  `json:"unit"`
	UnitPriceMinor int64   `json:"unit_price_minor"`
	Confidence     float64 `json:"confidence"`
	Uncertain      bool    `json:"uncertain"`
}

// ReportRecognizer reads a stored photo or PDF of a work sheet.
type ReportRecognizer interface {
	// Kind is shown to the member, so that a demo is never taken for real.
	Kind() string
	Recognize(ctx context.Context, file privatefiles.File) (Recognition, error)
}

// NewRecognizer returns nil in production: there is no real recognition yet,
// and invented works must not get into real reports.
func NewRecognizer(environment string) ReportRecognizer {
	if environment != "development" && environment != "test" {
		return nil
	}
	return MockRecognizer{Delay: time.Second}
}

//go:embed mock_recognition.json
var mockRecognition []byte

// MockRecognizer answers with a fixed result whatever the photo shows. A file
// name with "unreadable" or "partial" selects the other two results.
type MockRecognizer struct {
	Delay time.Duration
}

func (MockRecognizer) Kind() string { return "demo" }

func (mock MockRecognizer) Recognize(ctx context.Context, file privatefiles.File) (Recognition, error) {
	select {
	case <-ctx.Done():
		return Recognition{}, ctx.Err()
	case <-time.After(mock.Delay):
	}
	var results map[string]Recognition
	if err := json.Unmarshal(mockRecognition, &results); err != nil {
		return Recognition{}, fmt.Errorf("read mock recognition: %w", err)
	}
	name := strings.ToLower(file.Name)
	for _, status := range []string{recognizedUnreadable, recognizedPartial} {
		if strings.Contains(name, status) {
			return results[status], nil
		}
	}
	return results[recognizedComplete], nil
}

// review drops lines that a report could not hold and marks what a member has to check.
func (result *Recognition) review() {
	var sum int64
	lines := make([]RecognizedLine, 0, len(result.Lines))
	for _, line := range result.Lines {
		input := itemInput{Kind: line.Kind, Title: line.Title, Quantity: line.Quantity, Unit: line.Unit, UnitPriceMinor: line.UnitPriceMinor}
		if input.normalize() != nil || len(lines) == maxItems {
			result.Status = recognizedPartial
			continue
		}
		line.Title, line.Unit, line.Uncertain = input.Title, input.Unit, line.Confidence < certainFrom
		sum += input.totalMinor()
		lines = append(lines, line)
	}
	result.Lines = lines
	if result.OdometerKm != nil && (*result.OdometerKm < 0 || *result.OdometerKm > maxOdometerKm) {
		result.OdometerKm = nil
	}
	result.Uncertain = []string{}
	for field, confidence := range result.Confidence {
		if confidence < certainFrom {
			result.Uncertain = append(result.Uncertain, field)
		}
	}
	if result.TotalMinor != nil && *result.TotalMinor != sum && !slices.Contains(result.Uncertain, "total") {
		result.Uncertain = append(result.Uncertain, "total")
	}
	slices.Sort(result.Uncertain)
}
