// Package httpserver wires the Echo engine: middleware, routes and the
// health endpoints. It deliberately contains no domain logic.
package httpserver

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"pasat/apps/api/internal/appeals"
	"pasat/apps/api/internal/auth"
	"pasat/apps/api/internal/bookings"
	"pasat/apps/api/internal/catalog"
	"pasat/apps/api/internal/claims"
	"pasat/apps/api/internal/config"
	"pasat/apps/api/internal/dictionary"
	"pasat/apps/api/internal/favorites"
	"pasat/apps/api/internal/garage"
	"pasat/apps/api/internal/health"
	"pasat/apps/api/internal/members"
	"pasat/apps/api/internal/messaging"
	"pasat/apps/api/internal/notifications"
	"pasat/apps/api/internal/search"
	searchpostgres "pasat/apps/api/internal/search/postgres"
	"pasat/apps/api/internal/serviceoffers"
	"pasat/apps/api/internal/serviceprofile"
	"pasat/apps/api/internal/workreports"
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

	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.Logger.SetOutput(&slogWriter{logger: logger}) // route Echo internals into slog

	e.HTTPErrorHandler = ErrorHandler(logger)
	e.IPExtractor = auth.IPExtractor(cfg.ProxySharedSecret)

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
	smsSender := messaging.NewSMS(cfg.Environment, SMSConfig(cfg), logger)
	var otpSender auth.OTPSender
	otpTestCode := cfg.OTPTestCode
	if cfg.Environment == "production" {
		otpTestCode = "" // config.Load refuses it too; this covers any other way to build the config.
	}
	switch {
	case cfg.SMSGatewayURL != "":
		otpSender = auth.MessageOTPSender{Sender: smsSender}
	case otpTestCode != "":
		otpSender = auth.TestOTPSender{Code: otpTestCode}
	}

	health.NewHandler(pool).Register(e)
	catalog.NewHandler(pool).Register(e)
	tagDictionary := dictionary.New(pool)
	tagDictionary.Register(e, requireAuth)
	search.NewHandler(search.NewService(searchpostgres.NewStore(pool), tagDictionary).WithFreeTime(freeTime(pool)).WithFreeOnDay(
		func(ctx context.Context, pointIDs []string, minutes int, day string) ([]string, error) {
			return bookings.FreeOnDay(ctx, pool, pointIDs, minutes, day)
		}), search.Weights{
		Name:        cfg.SearchWeights.Name,
		VehicleMake: cfg.SearchWeights.VehicleMake,
		Work:        cfg.SearchWeights.Work,
		Text:        cfg.SearchWeights.Text,
		Quality:     search.QualityWeights(cfg.SearchQuality),
	}).Register(e)
	bookings.NewHandler(pool).Register(e, requireAuth)
	auth.NewHandler(pool, tokenManager, otpSender, otpTestCode, cfg.Environment == "development").Register(e, requireAuth)
	claims.NewHandler(pool, claims.Options{
		Environment: cfg.Environment,
		Secret:      cfg.AuthTokenSecret,
		TestCode:    otpTestCode,
		Sender:      smsSender,
	}).Register(e, requireAuth)
	members.NewHandler(pool).Register(e, requireAuth)
	notifications.NewHandler(pool, messaging.NewTelegram(cfg.TelegramURL, cfg.TelegramBotToken), smsSender != nil).Register(e, requireAuth)
	privateDir := cfg.PrivateDir
	if privateDir == "" {
		privateDir = config.DefaultPrivateDir
	}
	appeals.NewHandler(pool, privateDir).Register(e, requireAuth)
	favorites.NewHandler(pool).Register(e, requireAuth)
	garage.NewHandler(pool, currency, location, privateDir).Register(e, requireAuth)
	workreports.NewHandler(pool, currency, privateDir, workreports.NewRecognizer(cfg.Environment)).Register(e, requireAuth)
	uploadDir := cfg.UploadDir
	if uploadDir == "" {
		uploadDir = config.DefaultUploadDir
	}
	serviceprofile.NewHandler(pool, uploadDir).Register(e, requireAuth)
	serviceoffers.NewHandler(pool, currency).Register(e, requireAuth)

	return e
}

// freeTime lets the search use the booking calendar without depending on it.
func freeTime(pool *pgxpool.Pool) search.FreeTime {
	return func(ctx context.Context, pointIDs []string, minutes int) (map[string]search.NearestTime, error) {
		slots, err := bookings.NearestSlots(ctx, pool, pointIDs, minutes)
		if err != nil {
			return nil, err
		}
		result := make(map[string]search.NearestTime, len(slots))
		for _, slot := range slots {
			result[slot.AutoServicePointID] = search.NearestTime{StartsAt: slot.StartsAt, TimeZone: slot.TimeZone}
		}
		return result, nil
	}
}

// SMSConfig is shared by the request handlers and the notification worker.
func SMSConfig(cfg *config.Config) messaging.SMSConfig {
	return messaging.SMSConfig{URL: cfg.SMSGatewayURL, Token: cfg.SMSGatewayToken, From: cfg.SMSFrom}
}

// Address returns the listen address derived from the configuration.
func Address(cfg *config.Config) string {
	return fmt.Sprintf(":%d", cfg.Port)
}
