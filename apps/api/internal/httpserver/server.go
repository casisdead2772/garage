// Package httpserver wires the Echo engine: middleware, routes and the
// health endpoints. It deliberately contains no domain logic.
package httpserver

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/bookings"
	"pasat/apps/api/internal/catalog"
	"pasat/apps/api/internal/claims"
	"pasat/apps/api/internal/config"
	"pasat/apps/api/internal/favorites"
	"pasat/apps/api/internal/garage"
	"pasat/apps/api/internal/health"
	"pasat/apps/api/internal/search"
	searchpostgres "pasat/apps/api/internal/search/postgres"
	"pasat/apps/api/internal/serviceoffers"
	"pasat/apps/api/internal/serviceprofile"
)

// New builds the Echo engine with production middleware and routes.
func New(cfg *config.Config, logger *slog.Logger, pool *pgxpool.Pool) *echo.Echo {
	currency := cfg.Currency
	if currency == "" {
		currency = config.DefaultCurrency
	}
	location := cfg.Location
	if location == nil {
		location, _ = time.LoadLocation(config.DefaultTimeZone)
	}
	searchLanguage := cfg.SearchLanguage
	if searchLanguage == "" {
		searchLanguage = config.DefaultSearchLanguage
	}

	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.Logger.SetOutput(&slogWriter{logger: logger}) // route Echo internals into slog

	e.HTTPErrorHandler = ErrorHandler(logger)

	e.Use(middleware.RequestID())
	e.Use(RequestLogger(logger))
	e.Use(middleware.RecoverWithConfig(recoverConfig()))
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: cfg.AllowedOrigins,
		AllowMethods: []string{
			echo.GET, echo.POST, echo.PUT, echo.PATCH, echo.DELETE, echo.OPTIONS,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
			"Idempotency-Key",
		},
		MaxAge: 300,
	}))

	tokenManager := auth.NewTokenManager(cfg.AuthTokenSecret)
	requireAuth := auth.RequireAuth(tokenManager, pool)
	var otpSender auth.OTPSender
	if cfg.OTPTestCode != "" {
		otpSender = auth.TestOTPSender{Code: cfg.OTPTestCode}
	}

	health.NewHandler(pool).Register(e)
	catalog.NewHandler(pool).Register(e)
	search.NewHandler(search.NewService(searchpostgres.NewStore(pool, searchLanguage)), search.Weights{
		Name:        cfg.SearchWeights.Name,
		VehicleMake: cfg.SearchWeights.VehicleMake,
		Work:        cfg.SearchWeights.Work,
		Text:        cfg.SearchWeights.Text,
	}).Register(e)
	bookings.NewHandler(pool, currency).Register(e, requireAuth)
	auth.NewHandler(pool, tokenManager, otpSender, cfg.OTPTestCode).Register(e, requireAuth)
	claims.NewHandler(pool).Register(e, requireAuth)
	favorites.NewHandler(pool).Register(e, requireAuth)
	garage.NewHandler(pool, currency, location).Register(e, requireAuth)
	uploadDir := cfg.UploadDir
	if uploadDir == "" {
		uploadDir = config.DefaultUploadDir
	}
	serviceprofile.NewHandler(pool, uploadDir).Register(e, requireAuth)
	serviceoffers.NewHandler(pool, currency).Register(e, requireAuth)

	return e
}

// Address returns the listen address derived from the configuration.
func Address(cfg *config.Config) string {
	return fmt.Sprintf(":%d", cfg.Port)
}
