package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env            string
	Port           int
	DatabaseURL    string
	JWTSecret      string
	TokenTTL       time.Duration
	AllowedOrigins []string
	AppURL         string

	LDAP  LDAP
	Entra Entra
}

// LDAP configures sign-in with Active Directory (or any LDAP server).
// Leave LDAP_URL empty to disable it.
type LDAP struct {
	URL          string
	BindDN       string
	BindPassword string
	BaseDN       string
	UserFilter   string
	UserBind     string
	EmailDomain  string
	Label        string
}

// Entra configures "Entrar com Microsoft". Leave ENTRA_CLIENT_ID empty to disable.
type Entra struct {
	TenantID     string
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

func (c Config) IsProduction() bool { return c.Env == "production" }

// Load reads configuration from environment variables. Defaults are only
// meant for local development; production must set every secret explicitly.
func Load() (Config, error) {
	cfg := Config{
		Env:            getenv("APP_ENV", "development"),
		DatabaseURL:    getenv("DATABASE_URL", "postgres://lastro:lastro@localhost:5432/lastro?sslmode=disable"),
		JWTSecret:      getenv("JWT_SECRET", "dev-only-change-me-dev-only-change-me"),
		AllowedOrigins: splitList(getenv("CORS_ORIGINS", "http://localhost:5173")),
		AppURL:         getenv("APP_URL", "http://localhost:5173"),
		LDAP: LDAP{
			URL:          os.Getenv("LDAP_URL"),
			BindDN:       os.Getenv("LDAP_BIND_DN"),
			BindPassword: os.Getenv("LDAP_BIND_PASSWORD"),
			BaseDN:       os.Getenv("LDAP_BASE_DN"),
			UserFilter:   getenv("LDAP_USER_FILTER", "(sAMAccountName=%s)"),
			UserBind:     os.Getenv("LDAP_USER_BIND"),
			EmailDomain:  os.Getenv("LDAP_EMAIL_DOMAIN"),
			Label:        getenv("LDAP_LABEL", "Rede corporativa"),
		},
		Entra: Entra{
			TenantID:     getenv("ENTRA_TENANT_ID", "organizations"),
			ClientID:     os.Getenv("ENTRA_CLIENT_ID"),
			ClientSecret: os.Getenv("ENTRA_CLIENT_SECRET"),
			RedirectURL:  os.Getenv("ENTRA_REDIRECT_URL"),
		},
	}

	var err error
	if cfg.Port, err = strconv.Atoi(getenv("PORT", "8080")); err != nil {
		return cfg, fmt.Errorf("PORT: %w", err)
	}
	if cfg.TokenTTL, err = time.ParseDuration(getenv("TOKEN_TTL", "8h")); err != nil {
		return cfg, fmt.Errorf("TOKEN_TTL: %w", err)
	}

	if cfg.IsProduction() && strings.HasPrefix(cfg.JWTSecret, "dev-only") {
		return cfg, errors.New("JWT_SECRET precisa ser definido em produção")
	}
	if cfg.LDAP.URL != "" && cfg.LDAP.BaseDN == "" {
		return cfg, errors.New("LDAP_BASE_DN é obrigatório quando LDAP_URL está definido")
	}
	if len(cfg.JWTSecret) < 32 {
		return cfg, errors.New("JWT_SECRET precisa de ao menos 32 caracteres")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
