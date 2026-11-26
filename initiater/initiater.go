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

	"ST/handler"
	"ST/persistance"
	"ST/platform"
	"ST/service"
)

type config struct {
	BotToken     string
	Port         string
	VehiclesFile string
	StateFile    string
	Interval     time.Duration
	Env          string
	LogLevel     string
}

func LoadConfig() (config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return config{}, fmt.Errorf("read .env: %w", err)
	}
	get := func(key, def string) string {
		if value := os.Getenv(key); value != "" {
			return value
		}
		return def
	}

	cfg := config{
		BotToken:     os.Getenv("BOT_TOKEN"),
		Port:         get("PORT", "5000"),
		VehiclesFile: get("VEHICLES_FILE", "data/vehicles.json"),
		StateFile:    get("STATE_FILE", "data/state.json"),
		Env:          get("APP_ENV", "development"),
		LogLevel:     get("LOG_LEVEL", "info"),
		Interval:     10 * time.Second,
	}

	if cfg.BotToken == "" {
		return cfg, errors.New("BOT_TOKEN is required")
	}
	if s := os.Getenv("INTERVAL_SECONDS"); s != "" {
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

	log, err := platform.NewLogger(cfg.Env, cfg.LogLevel)
	if err != nil {
		return fmt.Errorf("logger: %w", err)
	}
	defer func() { _ = log.Sync() }()

	vehicles, err := persistance.LoadVehicles(cfg.VehiclesFile)
	if err != nil {
		return fmt.Errorf("vehicles: %w", err)
	}
	state, err := persistance.NewStateStore(cfg.StateFile)
	if err != nil {
		return fmt.Errorf("state: %w", err)
	}

	telegram := platform.NewTelegram(cfg.BotToken, log)
	tracker := service.NewTracker(vehicles, state, telegram, cfg.Interval, log)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler.New(tracker, log).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	log.Info("server started",
		zap.String("addr", srv.Addr),
		zap.Int("vehicles", vehicles.Len()),
		zap.Duration("interval", cfg.Interval))

	select {
	case err := <-errCh:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
	}

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
