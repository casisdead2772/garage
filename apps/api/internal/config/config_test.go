package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTestConfig(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func loadTestConfig(t *testing.T, contents string) (*Config, error) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://garage:test@localhost/garage")
	t.Setenv("AUTH_TOKEN_SECRET", "config-test-secret-that-is-at-least-32-bytes")
	t.Setenv("OTP_TEST_CODE", "")
	return Load(writeTestConfig(t, contents))
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := loadTestConfig(t, "{}\n")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.UploadDir != DefaultUploadDir || cfg.Port != 8080 || cfg.Environment != "development" {
		t.Fatalf("unexpected defaults: %#v", cfg)
	}
	if cfg.Currency != "PLN" || cfg.TimeZone != "Europe/Warsaw" || cfg.SearchLanguage != "polish" {
		t.Fatalf("unexpected regional defaults: %#v", cfg)
	}
	if cfg.Location == nil || cfg.Location.String() != cfg.TimeZone {
		t.Fatalf("location = %v, want %s", cfg.Location, cfg.TimeZone)
	}
	if cfg.SearchWeights != DefaultSearchWeights() {
		t.Fatalf("default search weights = %#v", cfg.SearchWeights)
	}
}

func TestLoadGroupedSettings(t *testing.T) {
	cfg, err := loadTestConfig(t, `
environment: test
server:
  port: 9090
  allowed_origins: [https://garage.example]
upload_dir: /srv/garage-uploads
regional:
  currency: eur
  time_zone: Europe/Berlin
search:
  language: german
  weights:
    name: 10.5
    vehicle_make: 60
    work: 30
    text: 0
`)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 9090 || cfg.UploadDir != "/srv/garage-uploads" || cfg.Currency != "EUR" || cfg.TimeZone != "Europe/Berlin" || cfg.SearchLanguage != "german" {
		t.Fatalf("unexpected configured values: %#v", cfg)
	}
	expected := SearchWeights{Name: 10.5, VehicleMake: 60, Work: 30, Text: 0}
	if cfg.SearchWeights != expected {
		t.Fatalf("configured search weights = %#v, want %#v", cfg.SearchWeights, expected)
	}
}

func TestLoadRejectsInvalidRegionalSettings(t *testing.T) {
	for name, contents := range map[string]string{
		"currency":        "regional:\n  currency: PL\n",
		"time zone":       "regional:\n  time_zone: Mars/City\n",
		"search language": "search:\n  language: polish'; DROP TABLE users; --\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := loadTestConfig(t, contents); err == nil {
				t.Fatal("invalid configuration unexpectedly succeeded")
			}
		})
	}
}

func TestLoadRejectsInvalidSearchWeights(t *testing.T) {
	for _, value := range []string{"heavy", "-1", "NaN", "+Inf"} {
		t.Run(value, func(t *testing.T) {
			contents := "search:\n  weights:\n    vehicle_make: " + value + "\n"
			if _, err := loadTestConfig(t, contents); err == nil {
				t.Fatalf("search weight %q unexpectedly succeeded", value)
			}
		})
	}
}

func TestLoadRejectsUnknownFields(t *testing.T) {
	if _, err := loadTestConfig(t, "regional:\n  currrency: PLN\n"); err == nil {
		t.Fatal("unknown field unexpectedly succeeded")
	}
}
