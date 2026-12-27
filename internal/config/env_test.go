package config

import "testing"

func TestLoadUsesLocalDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("SERVER_PORT", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("SYSTEM_ADMINS", "")

	cfg := Load()
	if cfg.AppEnv != "development" {
		t.Fatalf("AppEnv = %q, want development", cfg.AppEnv)
	}
	if cfg.SystemAdmins != "" {
		t.Fatalf("system admin access must default to disabled: %q", cfg.SystemAdmins)
	}
	if cfg.ServerPort != "3000" {
		t.Fatalf("ServerPort = %q, want 3000", cfg.ServerPort)
	}
	if cfg.DatabaseURL != "postgresql://postgres:postgres@localhost:5432/dalumn?sslmode=disable" {
		t.Fatalf("unexpected DatabaseURL: %q", cfg.DatabaseURL)
	}
}

func TestLoadUsesEnvironment(t *testing.T) {
	t.Setenv("SERVER_PORT", "8080")
	t.Setenv("HIVE_BASE_URL", "http://hive.test")
	t.Setenv("SYSTEM_ADMINS", "alice,bob")

	cfg := Load()
	if cfg.ServerPort != "8080" || cfg.HiveBaseURL != "http://hive.test" {
		t.Fatalf("Load() did not use environment values: %+v", cfg)
	}
	if cfg.SystemAdmins != "alice,bob" {
		t.Fatalf("SystemAdmins = %q", cfg.SystemAdmins)
	}
}

func TestValidateRejectsDevelopmentSecretsOutsideDevelopment(t *testing.T) {
	t.Setenv("APP_SECRET_KEY", "")
	t.Setenv("OIDC_CLIENT_SECRET", "")

	t.Setenv("APP_ENV", "development")
	if err := Load().Validate(); err != nil {
		t.Fatalf("development defaults rejected: %v", err)
	}

	t.Setenv("APP_ENV", "production")
	if err := Load().Validate(); err == nil {
		t.Fatal("development secrets accepted in production")
	}

	t.Setenv("APP_SECRET_KEY", "a-real-production-secret")
	t.Setenv("OIDC_CLIENT_SECRET", "real-oidc-secret")
	if err := Load().Validate(); err != nil {
		t.Fatalf("production secrets rejected: %v", err)
	}
}
