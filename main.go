package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/datasektionen/dalumn/internal/config"
	"github.com/datasektionen/dalumn/internal/database"
	"github.com/datasektionen/dalumn/internal/integrations"
	"github.com/datasektionen/dalumn/internal/web"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		slog.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err == nil {
		err = database.Migrate(ctx, db)
	}
	cancel()
	if err != nil {
		slog.Error("database initialization failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	var hive integrations.Hive
	var sso integrations.SSO
	var spam integrations.Spam
	if cfg.AppEnv == "development" {
		mocks := integrations.NewLocalMocks()
		hive, sso, spam = mocks.Hive, mocks.SSO, mocks.Spam
		if cfg.HiveAPIToken != "" {
			hive = integrations.NewHiveHTTP(cfg.HiveBaseURL, cfg.HiveAPIToken)
			slog.Info("using live Hive in development", "url", cfg.HiveBaseURL)
		}
	} else {
		if cfg.HiveAPIToken == "" {
			slog.Error("HIVE_API_TOKEN is required outside development")
			os.Exit(1)
		}
		clients := integrations.NewHTTPClients(cfg.HiveBaseURL, cfg.HiveAPIToken, cfg.SSOBaseURL, cfg.SpamBaseURL, cfg.SpamAPIKey)
		hive, sso, spam = clients.Hive, clients.SSO, clients.Spam
	}
	requestStore := database.NewRequestStore(db)
	handler, app, err := web.NewHandler(cfg, db, requestStore, hive, sso, spam)
	if err != nil {
		slog.Error("application initialization failed", "error", err)
		os.Exit(1)
	}
	server := &http.Server{
		Addr: ":" + cfg.ServerPort, Handler: handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-shutdownCtx.Done():
				return
			case <-ticker.C:
				app.ProcessNotifications(shutdownCtx)
			}
		}
	}()
	go func() {
		<-shutdownCtx.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			slog.Error("graceful shutdown failed", "error", err)
		}
	}()
	slog.Info("dAlumn listening", "port", cfg.ServerPort, "environment", cfg.AppEnv)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("HTTP server stopped unexpectedly", "error", err)
		os.Exit(1)
	}
}
