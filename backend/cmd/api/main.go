package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"lastro/internal/auth"
	"lastro/internal/config"
	"lastro/internal/domain"
	"lastro/internal/httpapi"
	"lastro/internal/store/postgres"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	setupLogger(cfg)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := connectWithRetry(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer store.Close()

	if err := store.Migrate(ctx); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	if err := bootstrapAdmin(ctx, store); err != nil {
		return fmt.Errorf("bootstrap admin: %w", err)
	}

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           httpapi.New(store, auth.NewTokens(cfg.JWTSecret, cfg.TokenTTL), apiOptions(cfg)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("api listening", "addr", srv.Addr, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// apiOptions turns on AD and Microsoft sign-in only when configured.
func apiOptions(cfg config.Config) httpapi.Options {
	opts := httpapi.Options{AllowedOrigins: cfg.AllowedOrigins, AppURL: cfg.AppURL}
	if cfg.LDAP.URL != "" {
		opts.Directory = auth.NewLDAPDirectory(auth.LDAPConfig{
			URL:          cfg.LDAP.URL,
			BindDN:       cfg.LDAP.BindDN,
			BindPassword: cfg.LDAP.BindPassword,
			BaseDN:       cfg.LDAP.BaseDN,
			UserFilter:   cfg.LDAP.UserFilter,
			UserBind:     cfg.LDAP.UserBind,
			EmailDomain:  cfg.LDAP.EmailDomain,
		})
		opts.LDAPLabel = cfg.LDAP.Label
		slog.Info("ldap sign-in enabled", "url", cfg.LDAP.URL)
	}
	entra := auth.EntraConfig{
		TenantID:     cfg.Entra.TenantID,
		ClientID:     cfg.Entra.ClientID,
		ClientSecret: cfg.Entra.ClientSecret,
		RedirectURL:  cfg.Entra.RedirectURL,
	}
	if entra.Enabled() {
		opts.Entra = auth.NewEntra(entra, cfg.JWTSecret)
		slog.Info("microsoft entra sign-in enabled", "tenant", entra.TenantID)
	}
	return opts
}

func setupLogger(cfg config.Config) {
	var h slog.Handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	if cfg.IsProduction() {
		h = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	}
	slog.SetDefault(slog.New(h))
}

// connectWithRetry waits for Postgres, which matters when both start
// together under docker compose.
func connectWithRetry(ctx context.Context, url string) (*postgres.Store, error) {
	var lastErr error
	for attempt := 1; attempt <= 10; attempt++ {
		store, err := postgres.Open(ctx, url)
		if err == nil {
			return store, nil
		}
		lastErr = err
		slog.Warn("database not ready", "attempt", attempt, "err", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(attempt) * time.Second):
		}
	}
	return nil, fmt.Errorf("database unavailable: %w", lastErr)
}

// bootstrapAdmin creates the first administrator from ADMIN_EMAIL and
// ADMIN_PASSWORD when the users table is empty.
func bootstrapAdmin(ctx context.Context, store *postgres.Store) error {
	n, err := store.CountUsers(ctx)
	if err != nil || n > 0 {
		return err
	}
	in := domain.UserInput{
		Name:     "Administrador",
		Email:    os.Getenv("ADMIN_EMAIL"),
		Password: os.Getenv("ADMIN_PASSWORD"),
		Role:     domain.RoleAdmin,
	}
	in.Normalize()
	if in.Email == "" {
		slog.Warn("no users yet: set ADMIN_EMAIL and ADMIN_PASSWORD or run the seed")
		return nil
	}
	if err := in.Validate(); err != nil {
		return err
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return err
	}
	_, err = store.CreateUser(ctx, nil, in, hash)
	if err == nil {
		slog.Info("admin user created", "email", in.Email)
	}
	return err
}
