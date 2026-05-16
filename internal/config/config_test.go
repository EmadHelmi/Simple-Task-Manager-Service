package config

import "testing"

func TestLoadUsesDefaults(t *testing.T) {
	t.Setenv("HTTP_PORT", "")
	t.Setenv("DATABASE_DSN", "")
	t.Setenv("APP_ENV", "")
	t.Setenv("AUTO_MIGRATE", "")
	t.Setenv("ENABLE_PPROF", "")

	cfg := Load()
	if cfg.HTTPPort != "8080" {
		t.Fatalf("HTTPPort = %q", cfg.HTTPPort)
	}
	if cfg.DatabaseDSN == "" {
		t.Fatal("expected default database DSN")
	}
	if cfg.Environment != "development" {
		t.Fatalf("Environment = %q", cfg.Environment)
	}
	if cfg.AutoMigrate {
		t.Fatal("AutoMigrate should default to false")
	}
	if cfg.EnablePprof {
		t.Fatal("EnablePprof should default to false")
	}
}

func TestLoadUsesEnvironment(t *testing.T) {
	t.Setenv("HTTP_PORT", "9090")
	t.Setenv("DATABASE_DSN", "postgres://example")
	t.Setenv("APP_ENV", "test")
	t.Setenv("AUTO_MIGRATE", "true")
	t.Setenv("ENABLE_PPROF", "true")

	cfg := Load()
	if cfg.HTTPPort != "9090" || cfg.DatabaseDSN != "postgres://example" || cfg.Environment != "test" || !cfg.AutoMigrate || !cfg.EnablePprof {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}
