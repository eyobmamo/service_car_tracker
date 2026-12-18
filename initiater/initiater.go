// Package initiater loads config and wires every layer together:
//
//	platform (zap, telegram) + persistance -> service -> handler -> http server
package initiater

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"go.uber.org/zap"

	// "ST/platform"
	"ST/platform/logger"
	"ST/platform/telegram"
	token_related "ST/platform/telegram/token_related"
)

type config struct {
	BotToken           string
	DatabaseURL        string
	Port               string
	VehiclesFile       string
	StateFile          string
	Interval           time.Duration
	Env                string
	LogLevel           string
	Key                string
	Iv                 string
	JWTSecretKey       string
	JWTAccessSecret    string
	JWTRefreshSecret   string
	JWTAccessDuration  time.Duration
	JWTRefreshDuration time.Duration
	JWTIssuer          string
}

func LoadConfig() (config, error) {
	env, err := godotenv.Read(".env")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return config{}, fmt.Errorf("read .env: %w", err)
	}
	get := func(key, def string) string {
		if value := os.Getenv(key); value != "" {
			return value
		}
		if value := env[key]; value != "" {
			return value
		}
		return def
	}

	cfg := config{
		BotToken:     get("BOT_TOKEN", ""),
		DatabaseURL:  get("DATABASE_URL", ""),
		Port:         get("PORT", "5000"),
		VehiclesFile: get("VEHICLES_FILE", "data/vehicles.json"),
		StateFile:    get("STATE_FILE", "data/state.json"),
		Env:          get("APP_ENV", "development"),
		LogLevel:     get("LOG_LEVEL", "info"),
		Interval:     10 * time.Second,

		JWTAccessSecret:    get("JWT_ACCESS_SECRET", ""),
		JWTRefreshSecret:   get("JWT_REFRESH_SECRET", ""),
		JWTAccessDuration:  15 * time.Minute,
		JWTRefreshDuration: 7 * 24 * time.Hour,
		JWTIssuer:          get("JWT_ISSUER", "ST"),
	}

	if cfg.BotToken == "" {
		return cfg, errors.New("BOT_TOKEN is required")
	}
	if s := get("INTERVAL_SECONDS", ""); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			return cfg, fmt.Errorf("INTERVAL_SECONDS must be a positive number, got %q", s)
		}
		cfg.Interval = time.Duration(n) * time.Second
	}

	return cfg, nil
}

func Run() error {
	cfg, err := LoadConfig()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	// log := logger.NewLogger(cfg.Env, cfg.LogLevel)
	// if err != nil {
	// 	return fmt.Errorf("logger: %w", err)
	// }
	// defer func() { _ = log.Sync() }()
	zapCfg := zap.NewDevelopmentConfig()
	if cfg.Env == "production" {
		zapCfg = zap.NewProductionConfig()
	}
	if lvl, err := zap.ParseAtomicLevel(cfg.LogLevel); err == nil {
		zapCfg.Level = lvl
	}

	zapLogger, err := zapCfg.Build()
	if err != nil {
		return fmt.Errorf("logger: %w", err)
	}
	defer func() { _ = zapLogger.Sync() }()

	log := logger.NewLogger(zapLogger, logger.Options{})

	// vehicles, err := persistance.LoadVehicles(cfg.VehiclesFile)
	// if err != nil {
	// 	return fmt.Errorf("vehicles: %w", err)
	// }
	// state, err := persistance.NewStateStore(cfg.StateFile)
	if err != nil {
		return fmt.Errorf("state: %w", err)
	}
	telegramClient := telegram.NewTelegramBot(cfg.BotToken, &log)

	// var tracker trackerport.LocationTracker = service.NewTracker(
	// 	state,
	// 	telegramClient,
	// 	cfg.Interval,
	// 	log,
	// )

	// locationHandler := handler.New(tracker, log)
	handlers := HandlerLayer{}

	tokenSecret := token_related.TokenSecret{
		JWTAccessSecret:    cfg.JWTAccessSecret,
		JWTRefreshSecret:   cfg.JWTRefreshSecret,
		JWTAccessDuration:  cfg.JWTAccessDuration,
		JWTRefreshDuration: cfg.JWTRefreshDuration,
		JWTIssuer:          cfg.JWTIssuer,
	}
	if cfg.DatabaseURL != "" {
		dbCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()
		persistence, err := InitPersistanceLayerWithURL(
			dbCtx,
			cfg.DatabaseURL,
			cfg.BotToken,
			tokenSecret,
			nil,
		)
		cancel()

		if err != nil {
			return fmt.Errorf("postgres persistence: %w", err)
		}
		defer persistence.Close()

		// Telegram platform adapter.
		// It only handles Telegram Bot API operations.
		locationSender, err := telegram.NewTelegramLocationSender(telegramClient)
		if err != nil {
			return fmt.Errorf("Telegram location sender: %w", err)
		}

		// Service layer receives the interface implementation.
		services := InitServiceLayer(
			persistence,
			locationSender,
		)

		handlers = InitHandlerLayer(
			services,
			log,
		)

		log.Info(context.Background(),
			"owner and vehicle routes enabled",
			zap.String("routes", "/owners, /vehicles"),
		)
	} else {
		log.Warn(
			context.Background(),
			"owner and vehicle routes disabled",
			zap.String("reason", "DATABASE_URL is not set"),
		)
	}
	httpHandler := InitRouter(handlers, cfg, log)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpHandler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	log.Info(context.Background(), "server started",
		zap.String("addr", srv.Addr),

		zap.Duration("interval", cfg.Interval))

	select {
	case err := <-errCh:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
	}

	log.Info(context.Background(), "shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
