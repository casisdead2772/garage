package config

import (
	"os"
	"path/filepath"
	"strings"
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
	if cfg.Currency != "PLN" || cfg.TimeZone != "Europe/Warsaw" {
		t.Fatalf("unexpected regional defaults: %#v", cfg)
	}
	if cfg.Location == nil || cfg.Location.String() != cfg.TimeZone {
		t.Fatalf("location = %v, want %s", cfg.Location, cfg.TimeZone)
	}
	if cfg.SearchQuality != DefaultSearchQuality() {
		t.Fatalf("default search quality = %#v", cfg.SearchQuality)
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
  weights:
    name: 10.5
    vehicle_make: 60
    work: 30
    text: 0
  quality:
    verified: 15
`)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 9090 || cfg.UploadDir != "/srv/garage-uploads" || cfg.Currency != "EUR" || cfg.TimeZone != "Europe/Berlin" {
		t.Fatalf("unexpected configured values: %#v", cfg)
	}
	quality := DefaultSearchQuality()
	quality.Verified = 15
	if cfg.SearchQuality != quality {
		t.Fatalf("configured search quality = %#v, want %#v", cfg.SearchQuality, quality)
	}
	expected := SearchWeights{Name: 10.5, VehicleMake: 60, Work: 30, Text: 0}
	if cfg.SearchWeights != expected {
		t.Fatalf("configured search weights = %#v, want %#v", cfg.SearchWeights, expected)
	}
}

func TestLoadLocalOverrides(t *testing.T) {
	path := writeTestConfig(t, `
environment: test
regional:
  currency: PLN
  time_zone: Europe/Warsaw
notifications:
  public_url: http://localhost:3000
`)
	localPath := localConfigPath(path)
	if err := os.WriteFile(localPath, []byte("server:\n  port: 9090\nregional:\n  currency: byn\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DATABASE_URL", "postgres://garage:test@localhost/garage")
	t.Setenv("AUTH_TOKEN_SECRET", "config-test-secret-that-is-at-least-32-bytes")

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 9090 || cfg.Currency != "BYN" {
		t.Fatalf("local overrides were not applied: %#v", cfg)
	}
	if cfg.TimeZone != "Europe/Warsaw" || cfg.PublicURL != "http://localhost:3000" {
		t.Fatalf("local overrides replaced unrelated settings: %#v", cfg)
	}
}

func TestLoadRejectsInvalidRegionalSettings(t *testing.T) {
	for name, contents := range map[string]string{
		"currency":  "regional:\n  currency: PL\n",
		"time zone": "regional:\n  time_zone: Mars/City\n",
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

func TestLoadEnvironmentSecrets(t *testing.T) {
	const secret = "config-test-secret-that-is-at-least-32-bytes"
	for _, test := range []struct {
		name, environment, testCode, proxySecret string
		wantCode                                 string
		wantErr                                  bool
	}{
		{name: "development has a shared code", environment: "development", wantCode: "123456"},
		{name: "production has no code", environment: "production", proxySecret: secret},
		{name: "production refuses a code", environment: "production", testCode: "123456", proxySecret: secret, wantErr: true},
		{name: "production needs a proxy secret", environment: "production", wantErr: true},
		{name: "production refuses the development proxy secret", environment: "production", proxySecret: developmentProxySecret, wantErr: true},
		{name: "misspelled production", environment: "prod", wantErr: true},
		{name: "production in capitals", environment: "Production", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", "postgres://garage:test@localhost/garage")
			t.Setenv("AUTH_TOKEN_SECRET", secret)
			t.Setenv("OTP_TEST_CODE", test.testCode)
			t.Setenv("PROXY_SHARED_SECRET", test.proxySecret)
			t.Setenv("SMS_GATEWAY_URL", "https://sms.example/send")
			cfg, err := Load(writeTestConfig(t, "environment: "+test.environment+"\nnotifications:\n  public_url: https://garage.example\n"))
			if (err != nil) != test.wantErr {
				t.Fatalf("Load() error = %v", err)
			}
			if err == nil && cfg.OTPTestCode != test.wantCode {
				t.Fatalf("test code = %q, want %q", cfg.OTPTestCode, test.wantCode)
			}
		})
	}
}

func TestLoadNotificationSettings(t *testing.T) {
	const (
		secret     = "config-test-secret-that-is-at-least-32-bytes"
		production = "environment: production\nnotifications:\n  public_url: https://garage.example\n"
		gateway    = "https://sms.example/send"
	)
	for _, test := range []struct {
		name, contents, gateway, token string
		wantErr                        bool
	}{
		{name: "development needs nothing", contents: "environment: development\n"},
		{name: "development accepts a local trap", contents: "environment: development\n", gateway: "http://buggregator:8000/sms"},
		{name: "production with a gateway", contents: production, gateway: gateway, token: "123:abc_DEF-1"},
		{name: "production without a gateway", contents: production, wantErr: true},
		{name: "production over plain http", contents: production, gateway: "http://buggregator:8000/sms", wantErr: true},
		{name: "production with a local site", contents: "environment: production\n", gateway: gateway, wantErr: true},
		{name: "malformed bot token", contents: production, gateway: gateway, token: "secret-value", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", "postgres://garage:test@localhost/garage")
			t.Setenv("AUTH_TOKEN_SECRET", secret)
			t.Setenv("PROXY_SHARED_SECRET", secret)
			t.Setenv("OTP_TEST_CODE", "")
			t.Setenv("SMS_GATEWAY_URL", test.gateway)
			t.Setenv("TELEGRAM_BOT_TOKEN", test.token)
			_, err := Load(writeTestConfig(t, test.contents))
			if (err != nil) != test.wantErr {
				t.Fatalf("Load() error = %v", err)
			}
			if err != nil && test.token != "" && strings.Contains(err.Error(), test.token) {
				t.Fatalf("the error contains the secret: %v", err)
			}
		})
	}
}
