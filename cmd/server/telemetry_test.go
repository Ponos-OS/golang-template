package main

import (
	"log/slog"
	"testing"

	"go.uber.org/fx/fxtest"

	"github.com/kasir-barati/base/internal/config"
	"github.com/kasir-barati/base/internal/telemetry"
)

func TestTelemetryProvider(t *testing.T) {
	lc := fxtest.NewLifecycle(t)

	tel, err := TelemetryProvider(lc, &config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if tel == nil {
		t.Fatal("expected telemetry")
	}

	lc.RequireStart().RequireStop()
}

func TestLoggerProviderSetsDefault(t *testing.T) {
	previous := slog.Default()
	t.Cleanup(func() { slog.SetDefault(previous) })

	logger := LoggerProvider(&telemetry.Telemetry{})

	if slog.Default().Handler() != logger.Handler() {
		t.Error("expected the logger to be the slog default")
	}
}
