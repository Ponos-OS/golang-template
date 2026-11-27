package main

import "testing"

func TestConfigProvider(t *testing.T) {
	const url = "postgres://localhost/db"
	t.Setenv("DATABASE_URL", url)
	t.Setenv("OTEL_ENABLED", "false")
	t.Setenv("OTEL_LOG_SHIPPING", "stdout")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")

	cfg, err := ConfigProvider()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DatabaseURL != url {
		t.Errorf("got %q, want %q", cfg.DatabaseURL, url)
	}
}

func TestConfigProviderInvalidEnvironment(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	if _, err := ConfigProvider(); err == nil {
		t.Fatal("expected an error")
	}
}
