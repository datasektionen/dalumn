package config

import (
	"errors"
	"os"
)

const (
	devAppSecretKey = "development-secret-key-change-me-before-deploy"
	devOIDCSecret   = "client-secret"
)

type Config struct {
	AppEnv       string
	ServerPort   string
	ServerURL    string
	DatabaseURL  string
	HiveBaseURL  string
	HiveAPIToken string
	SSOBaseURL   string
	SpamBaseURL  string
	SpamAPIKey   string
	OIDCProvider string
	OIDCClientID string
	OIDCSecret   string
	OIDCRedirect string
	AppSecretKey string
}

func Load() Config {
	return Config{
		AppEnv:       getEnv("APP_ENV", "development"),
		ServerPort:   getEnv("SERVER_PORT", "3000"),
		ServerURL:    getEnv("SERVER_URL", "http://localhost:3000"),
		DatabaseURL:  getEnv("DATABASE_URL", "postgresql://postgres:postgres@localhost:5432/dalumn?sslmode=disable"),
		HiveBaseURL:  getEnv("HIVE_BASE_URL", "https://hive.datasektionen.se/api/v1"),
		HiveAPIToken: os.Getenv("HIVE_API_TOKEN"),
		SSOBaseURL:   getEnv("SSO_BASE_URL", "http://sso.nomad.dsekt.internal"),
		SpamBaseURL:  getEnv("SPAM_BASE_URL", "https://spam.datasektionen.se"),
		SpamAPIKey:   os.Getenv("SPAM_API_KEY"),
		OIDCProvider: getEnv("OIDC_PROVIDER", "http://localhost:7003"),
		OIDCClientID: getEnv("OIDC_CLIENT_ID", "client-id"),
		OIDCSecret:   getEnv("OIDC_CLIENT_SECRET", devOIDCSecret),
		OIDCRedirect: getEnv("OIDC_REDIRECT_URL", "http://localhost:3000/auth/callback"),
		AppSecretKey: getEnv("APP_SECRET_KEY", devAppSecretKey),
	}
}

func (c Config) Validate() error {
	if c.AppEnv == "development" {
		return nil
	}
	var errs []error
	if c.AppSecretKey == devAppSecretKey {
		errs = append(errs, errors.New("APP_SECRET_KEY must be set outside development"))
	}
	if c.OIDCSecret == devOIDCSecret {
		errs = append(errs, errors.New("OIDC_CLIENT_SECRET must be set outside development"))
	}
	if c.SpamAPIKey == "" {
		errs = append(errs, errors.New("SPAM_API_KEY must be set outside development"))
	}
	return errors.Join(errs...)
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
