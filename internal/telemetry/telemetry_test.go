package telemetry_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"go.opentelemetry.io/otel"
	"go.uber.org/goleak"

	"github.com/kasir-barati/base/internal/config"
	"github.com/kasir-barati/base/internal/telemetry"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

// startCollector fakes an OTLP/HTTP collector and returns the paths it received.
func startCollector(t *testing.T) func() []string {
	t.Helper()

	var (
		mu    sync.Mutex
		paths []string
	)
	server := httptest.NewServer(http.HandlerFunc(
		func(_ http.ResponseWriter, r *http.Request) {
			mu.Lock()
			defer mu.Unlock()
			paths = append(paths, r.URL.Path)
		},
	))
	t.Cleanup(server.Close)
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", server.URL)
	t.Setenv("OTEL_TRACES_SAMPLER", "always_on")

	return func() []string {
		mu.Lock()
		defer mu.Unlock()

		return slices.Clone(paths)
	}
}

func TestNewDisabled(t *testing.T) {
	tel, err := telemetry.New(t.Context(), config.Otel{
		LogShipping: config.LogShippingOTLP,
	})
	if err != nil {
		t.Fatal(err)
	}
	if tel.LogHandler() != nil {
		t.Error("disabled telemetry should not ship logs")
	}
	if err = tel.Shutdown(t.Context()); err != nil {
		t.Error(err)
	}
}

func TestNewShipsTracesOnly(t *testing.T) {
	received := startCollector(t)

	tel, err := telemetry.New(t.Context(), config.Otel{
		Enabled:     true,
		LogShipping: config.LogShippingStdout,
	})
	if err != nil {
		t.Fatal(err)
	}
	if tel.LogHandler() != nil {
		t.Error("stdout log shipping should not have a log handler")
	}

	_, span := otel.Tracer("test").Start(t.Context(), "span")
	span.End()
	if err = tel.Shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}

	if got := received(); !slices.Equal(got, []string{"/v1/traces"}) {
		t.Errorf("collector received %v", got)
	}
}

func TestNewShipsLogs(t *testing.T) {
	received := startCollector(t)

	tel, err := telemetry.New(t.Context(), config.Otel{
		Enabled:     true,
		LogShipping: config.LogShippingOTLP,
	})
	if err != nil {
		t.Fatal(err)
	}
	handler := tel.LogHandler()
	if handler == nil {
		t.Fatal("expected a log handler")
	}

	slog.New(handler).InfoContext(t.Context(), "hello")
	if err = tel.Shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}

	if got := received(); !slices.Equal(got, []string{"/v1/logs"}) {
		t.Errorf("collector received %v", got)
	}
}
