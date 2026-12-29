// Package config loads grouped application settings from YAML and secrets from
// environment variables. Secrets are never logged.
package config

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const developmentAuthSecret = "garage-local-development-secret-change-before-production"
const developmentProxySecret = "garage-local-development-proxy-secret-change-before-production"
const DefaultUploadDir = "uploads"

// DefaultPrivateDir holds documents that no public route may serve.
const DefaultPrivateDir = "private"
const DefaultCurrency = "PLN"
const DefaultTimeZone = "Europe/Warsaw"
const DefaultPublicURL = "http://localhost:3000"
const DefaultTelegramURL = "https://api.telegram.org"

var telegramTokenPattern = regexp.MustCompile(`^[0-9]+:[A-Za-z0-9_-]+$`)
var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

type SearchWeights struct {
	Name        float64 `yaml:"name"`
	VehicleMake float64 `yaml:"vehicle_make"`
	Work        float64 `yaml:"work"`
	Text        float64 `yaml:"text"`
}

func DefaultSearchWeights() SearchWeights {
	return SearchWeights{Name: 20, VehicleMake: 20, Work: 20, Text: 20}
}

// SearchQuality orders equally relevant services. The weights are relative to each other. The
// fields are those of search.QualityWeights.
type SearchQuality struct {
	Distance     float64 `yaml:"distance"`
	FreeTime     float64 `yaml:"free_time"`
	OpenNow      float64 `yaml:"open_now"`
	Verified     float64 `yaml:"verified"`
	CompleteCard float64 `yaml:"complete_card"`
	Rotation     float64 `yaml:"rotation"`
}

func DefaultSearchQuality() SearchQuality {
	return SearchQuality{Distance: 30, FreeTime: 20, OpenNow: 10, Verified: 6, CompleteCard: 4, Rotation: 2}
}

type Config struct {
	Port            int
	DatabaseURL     string
	AllowedOrigins  []string
	Environment     string
	AuthTokenSecret string
	OTPTestCode     string
	// ProxySharedSecret lets our web servers report the address of the browser.
	ProxySharedSecret string
	UploadDir         string
	PrivateDir        string
	SearchWeights     SearchWeights
	SearchQuality     SearchQuality
	Currency          string
	TimeZone          string
	Location          *time.Location
	// PublicURL is the address of the web site used in links of notifications.
	PublicURL string
	// SMSGatewayURL is empty when messages are only logged (development).
	SMSGatewayURL    string
	SMSGatewayToken  string
	SMSFrom          string
	TelegramURL      string
	TelegramBotToken string
}

type fileConfig struct {
	Environment string `yaml:"environment"`
	Server      struct {
		Port           int      `yaml:"port"`
		AllowedOrigins []string `yaml:"allowed_origins"`
	} `yaml:"server"`
	UploadDir string `yaml:"upload_dir"`
	// PrivateDir holds appeal documents. It must be outside UploadDir.
	PrivateDir string `yaml:"private_dir"`
	Regional   struct {
		Currency string `yaml:"currency"`
		TimeZone string `yaml:"time_zone"`
	} `yaml:"regional"`
	Search struct {
		Weights SearchWeights `yaml:"weights"`
		Quality SearchQuality `yaml:"quality"`
	} `yaml:"search"`
	Notifications struct {
		PublicURL   string `yaml:"public_url"`
		SMSFrom     string `yaml:"sms_from"`
		TelegramURL string `yaml:"telegram_url"`
	} `yaml:"notifications"`
}

func defaultFileConfig() fileConfig {
	cfg := fileConfig{
		Environment: "development",
		UploadDir:   DefaultUploadDir,
		PrivateDir:  DefaultPrivateDir,
	}
	cfg.Server.Port = 8080
	cfg.Server.AllowedOrigins = []string{"http://localhost:3000", "http://localhost:3001"}
	cfg.Regional.Currency = DefaultCurrency
	cfg.Regional.TimeZone = DefaultTimeZone
	cfg.Search.Weights = DefaultSearchWeights()
	cfg.Search.Quality = DefaultSearchQuality()
	cfg.Notifications.PublicURL = DefaultPublicURL
	cfg.Notifications.TelegramURL = DefaultTelegramURL
	return cfg
}

func decodeFile(path string, values *fileConfig) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	return decoder.Decode(values)
}

func localConfigPath(path string) string {
	extension := filepath.Ext(path)
	return strings.TrimSuffix(path, extension) + ".local" + extension
}

func Load(path string) (*Config, error) {
	if strings.TrimSpace(path) == "" {
		path = "config.yaml"
	}
	values := defaultFileConfig()
	if err := decodeFile(path, &values); err != nil {
		return nil, fmt.Errorf("load config file: %w", err)
	}
	if err := decodeFile(localConfigPath(path), &values); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load local config file: %w", err)
	}

	cfg := &Config{
		Port:              values.Server.Port,
		DatabaseURL:       strings.TrimSpace(os.Getenv("DATABASE_URL")),
		AllowedOrigins:    values.Server.AllowedOrigins,
		Environment:       strings.TrimSpace(values.Environment),
		AuthTokenSecret:   strings.TrimSpace(os.Getenv("AUTH_TOKEN_SECRET")),
		OTPTestCode:       strings.TrimSpace(os.Getenv("OTP_TEST_CODE")),
		ProxySharedSecret: strings.TrimSpace(os.Getenv("PROXY_SHARED_SECRET")),
		UploadDir:         strings.TrimSpace(values.UploadDir),
		PrivateDir:        strings.TrimSpace(values.PrivateDir),
		SearchWeights:     values.Search.Weights,
		SearchQuality:     values.Search.Quality,
		Currency:          strings.ToUpper(strings.TrimSpace(values.Regional.Currency)),
		TimeZone:          strings.TrimSpace(values.Regional.TimeZone),
		PublicURL:         strings.TrimRight(strings.TrimSpace(values.Notifications.PublicURL), "/"),
		SMSGatewayURL:     strings.TrimSpace(os.Getenv("SMS_GATEWAY_URL")),
		SMSGatewayToken:   strings.TrimSpace(os.Getenv("SMS_GATEWAY_TOKEN")),
		SMSFrom:           strings.TrimSpace(values.Notifications.SMSFrom),
		TelegramURL:       strings.TrimRight(strings.TrimSpace(values.Notifications.TelegramURL), "/"),
		TelegramBotToken:  strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN")),
	}

	if cfg.Port < 1 || cfg.Port > 65535 {
		return nil, fmt.Errorf("server.port must be an integer between 1 and 65535")
	}
	if len(cfg.AllowedOrigins) == 0 {
		return nil, fmt.Errorf("server.allowed_origins must contain at least one origin")
	}
	if cfg.UploadDir == "" {
		return nil, fmt.Errorf("upload_dir must not be empty")
	}
	if cfg.PrivateDir == "" || insideDir(cfg.UploadDir, cfg.PrivateDir) {
		return nil, fmt.Errorf("private_dir must be set and must be outside upload_dir")
	}
	if !currencyPattern.MatchString(cfg.Currency) {
		return nil, fmt.Errorf("regional.currency must be a three-letter ISO 4217 code")
	}
	location, err := time.LoadLocation(cfg.TimeZone)
	if err != nil {
		return nil, fmt.Errorf("invalid regional.time_zone %q: %w", cfg.TimeZone, err)
	}
	cfg.Location = location
	if err := validateSearchWeights(cfg.SearchWeights, cfg.SearchQuality); err != nil {
		return nil, err
	}
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	// Only known names are accepted: a misspelled "production" would otherwise
	// run with the development secret and the shared test code.
	if cfg.Environment != "development" && cfg.Environment != "test" && cfg.Environment != "production" {
		return nil, fmt.Errorf("environment must be development, test or production")
	}
	if cfg.AuthTokenSecret == "" && cfg.Environment != "production" {
		cfg.AuthTokenSecret = developmentAuthSecret
	}
	if cfg.OTPTestCode == "" && cfg.Environment != "production" {
		cfg.OTPTestCode = "123456"
	}
	if len(cfg.AuthTokenSecret) < 32 {
		return nil, fmt.Errorf("AUTH_TOKEN_SECRET must contain at least 32 characters")
	}
	if cfg.Environment == "production" && cfg.OTPTestCode != "" {
		return nil, fmt.Errorf("OTP_TEST_CODE must not be set in production")
	}
	if cfg.Environment == "production" && cfg.AuthTokenSecret == developmentAuthSecret {
		return nil, fmt.Errorf("AUTH_TOKEN_SECRET must be replaced in production")
	}
	if cfg.ProxySharedSecret == "" && cfg.Environment != "production" {
		cfg.ProxySharedSecret = developmentProxySecret
	}
	if cfg.Environment == "production" && cfg.ProxySharedSecret == developmentProxySecret {
		return nil, fmt.Errorf("PROXY_SHARED_SECRET must be replaced in production")
	}
	if len(cfg.ProxySharedSecret) < 32 {
		return nil, fmt.Errorf("PROXY_SHARED_SECRET must contain at least 32 characters")
	}

	if err := validateNotifications(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// validateNotifications never puts a value of a secret into its error.
func validateNotifications(cfg *Config) error {
	production := cfg.Environment == "production"
	if !validURL(cfg.PublicURL, production) {
		return fmt.Errorf("notifications.public_url must be an absolute URL, with https in production")
	}
	if !validURL(cfg.TelegramURL, production) {
		return fmt.Errorf("notifications.telegram_url must be an absolute URL, with https in production")
	}
	// Sign-in codes are sent only by SMS, so production cannot work without a gateway.
	if production && cfg.SMSGatewayURL == "" {
		return fmt.Errorf("SMS_GATEWAY_URL is required in production: sign-in codes are sent by SMS")
	}
	if cfg.SMSGatewayURL != "" && !validURL(cfg.SMSGatewayURL, production) {
		return fmt.Errorf("SMS_GATEWAY_URL must be an absolute URL, with https in production")
	}
	if cfg.TelegramBotToken != "" && !telegramTokenPattern.MatchString(cfg.TelegramBotToken) {
		return fmt.Errorf("TELEGRAM_BOT_TOKEN has an invalid format")
	}
	return nil
}

func validURL(value string, requireHTTPS bool) bool {
	parsed, err := url.Parse(value)
	return err == nil && parsed.Host != "" && (parsed.Scheme == "https" || !requireHTTPS && parsed.Scheme == "http")
}

func insideDir(parent, child string) bool {
	relative, err := filepath.Rel(filepath.Clean(parent), filepath.Clean(child))
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func validateSearchWeights(weights SearchWeights, quality SearchQuality) error {
	for name, value := range map[string]float64{
		"search.weights.name":         weights.Name,
		"search.weights.vehicle_make": weights.VehicleMake,
		"search.weights.work":         weights.Work,
		"search.weights.text":         weights.Text,

		"search.quality.distance":      quality.Distance,
		"search.quality.free_time":     quality.FreeTime,
		"search.quality.open_now":      quality.OpenNow,
		"search.quality.verified":      quality.Verified,
		"search.quality.complete_card": quality.CompleteCard,
		"search.quality.rotation":      quality.Rotation,
	} {
		if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
			return fmt.Errorf("%s must be a finite non-negative number", name)
		}
	}
	return nil
}
