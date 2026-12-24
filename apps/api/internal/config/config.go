// Package config loads grouped application settings from YAML and secrets from
// environment variables. Secrets are never logged.
package config

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const developmentAuthSecret = "garage-local-development-secret-change-before-production"
const DefaultUploadDir = "uploads"
const DefaultCurrency = "PLN"
const DefaultTimeZone = "Europe/Warsaw"
const DefaultSearchLanguage = "polish"

var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)
var searchLanguagePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

type SearchWeights struct {
	Name        float64 `yaml:"name"`
	VehicleMake float64 `yaml:"vehicle_make"`
	Work        float64 `yaml:"work"`
	Text        float64 `yaml:"text"`
}

func DefaultSearchWeights() SearchWeights {
	return SearchWeights{Name: 20, VehicleMake: 20, Work: 20, Text: 20}
}

type Config struct {
	Port            int
	DatabaseURL     string
	AllowedOrigins  []string
	Environment     string
	AuthTokenSecret string
	OTPTestCode     string
	UploadDir       string
	SearchWeights   SearchWeights
	Currency        string
	TimeZone        string
	Location        *time.Location
	SearchLanguage  string
}

type fileConfig struct {
	Environment string `yaml:"environment"`
	Server      struct {
		Port           int      `yaml:"port"`
		AllowedOrigins []string `yaml:"allowed_origins"`
	} `yaml:"server"`
	UploadDir string `yaml:"upload_dir"`
	Regional  struct {
		Currency string `yaml:"currency"`
		TimeZone string `yaml:"time_zone"`
	} `yaml:"regional"`
	Search struct {
		Language string        `yaml:"language"`
		Weights  SearchWeights `yaml:"weights"`
	} `yaml:"search"`
}

func defaultFileConfig() fileConfig {
	cfg := fileConfig{
		Environment: "development",
		UploadDir:   DefaultUploadDir,
	}
	cfg.Server.Port = 8080
	cfg.Server.AllowedOrigins = []string{"http://localhost:3000", "http://localhost:3001"}
	cfg.Regional.Currency = DefaultCurrency
	cfg.Regional.TimeZone = DefaultTimeZone
	cfg.Search.Language = DefaultSearchLanguage
	cfg.Search.Weights = DefaultSearchWeights()
	return cfg
}

func Load(path string) (*Config, error) {
	if strings.TrimSpace(path) == "" {
		path = "config.yaml"
	}
	values := defaultFileConfig()
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open config file: %w", err)
	}
	defer file.Close()
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(&values); err != nil {
		return nil, fmt.Errorf("decode config file: %w", err)
	}

	cfg := &Config{
		Port:            values.Server.Port,
		DatabaseURL:     strings.TrimSpace(os.Getenv("DATABASE_URL")),
		AllowedOrigins:  values.Server.AllowedOrigins,
		Environment:     strings.TrimSpace(values.Environment),
		AuthTokenSecret: strings.TrimSpace(os.Getenv("AUTH_TOKEN_SECRET")),
		OTPTestCode:     strings.TrimSpace(os.Getenv("OTP_TEST_CODE")),
		UploadDir:       strings.TrimSpace(values.UploadDir),
		SearchWeights:   values.Search.Weights,
		Currency:        strings.ToUpper(strings.TrimSpace(values.Regional.Currency)),
		TimeZone:        strings.TrimSpace(values.Regional.TimeZone),
		SearchLanguage:  strings.TrimSpace(values.Search.Language),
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
	if !currencyPattern.MatchString(cfg.Currency) {
		return nil, fmt.Errorf("regional.currency must be a three-letter ISO 4217 code")
	}
	location, err := time.LoadLocation(cfg.TimeZone)
	if err != nil {
		return nil, fmt.Errorf("invalid regional.time_zone %q: %w", cfg.TimeZone, err)
	}
	cfg.Location = location
	if !searchLanguagePattern.MatchString(cfg.SearchLanguage) {
		return nil, fmt.Errorf("search.language must be a PostgreSQL text search configuration name")
	}
	if err := validateSearchWeights(cfg.SearchWeights); err != nil {
		return nil, err
	}
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.Environment == "" {
		return nil, fmt.Errorf("environment must not be empty")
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

	return cfg, nil
}

func validateSearchWeights(weights SearchWeights) error {
	for name, value := range map[string]float64{
		"search.weights.name":         weights.Name,
		"search.weights.vehicle_make": weights.VehicleMake,
		"search.weights.work":         weights.Work,
		"search.weights.text":         weights.Text,
	} {
		if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
			return fmt.Errorf("%s must be a finite non-negative number", name)
		}
	}
	return nil
}
