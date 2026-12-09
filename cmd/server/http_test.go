package main

import (
	"bytes"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace/noop"
	"go.uber.org/fx"

	"github.com/kasir-barati/base/internal/logging"
)

type hookRecorder struct{ hooks []fx.Hook }

func (r *hookRecorder) Append(hook fx.Hook) {
	r.hooks = append(r.hooks, hook)
}

func serve(
	t *testing.T,
	h http.Handler,
	method, path string,
	header http.Header,
) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(
		t.Context(),
		method,
		path,
		http.NoBody,
	)
	maps.Copy(req.Header, header)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	return rec
}

func TestNewHTTPRouterRoutes(t *testing.T) {
	tests := map[string]struct {
		path   string
		status int
		body   string
	}{
		"health":  {"/health", http.StatusOK, "ok"},
		"hello":   {"/api/v1/hello/", http.StatusOK, "Hello, World!"},
		"unknown": {"/unknown", http.StatusNotFound, "404 page not found\n"},
	}
	router, err := NewHTTPRouter(nil, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rec := serve(t, router, http.MethodGet, tt.path, nil)

			if rec.Code != tt.status || rec.Body.String() != tt.body {
				t.Errorf("got %d %q", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestNewHTTPRouterLogsRequestID(t *testing.T) {
	var out bytes.Buffer
	router, err := NewHTTPRouter(
		nil,
		slog.New(slog.NewTextHandler(&out, nil)),
	)
	if err != nil {
		t.Fatal(err)
	}

	serve(t, router, http.MethodGet, "/health", http.Header{
		"X-Request-Id": {"abc123"},
	})

	if want := logging.KeyRequestID + "=abc123"; !strings.Contains(
		out.String(),
		want,
	) {
		t.Errorf("log should contain %q: %s", want, out.String())
	}
}

func TestNewHTTPRouterCORSPreflight(t *testing.T) {
	const origin = "http://localhost:3000"
	router, err := NewHTTPRouter(nil, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}

	rec := serve(t, router, http.MethodOptions, "/health", http.Header{
		"Origin":                        {origin},
		"Access-Control-Request-Method": {http.MethodPost},
	})

	header := rec.Header()
	if got := header.Get("Access-Control-Allow-Origin"); got != origin {
		t.Errorf("allowed origin: got %q", got)
	}
	if got := header.Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Errorf("allow credentials: got %q", got)
	}
}

func TestTracedSkipsHealth(t *testing.T) {
	spans := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(
		sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)),
	)
	t.Cleanup(func() { otel.SetTracerProvider(noop.NewTracerProvider()) })
	h := traced(http.NotFoundHandler())

	serve(t, h, http.MethodGet, "/health", nil)
	if got := len(spans.Ended()); got != 0 {
		t.Fatalf("health should not be traced, got %d spans", got)
	}

	serve(t, h, http.MethodGet, "/api/v1/hello/", nil)
	if got := len(spans.Ended()); got != 1 {
		t.Errorf("got %d spans, want 1", got)
	}
}

func TestNewHTTPServer(t *testing.T) {
	lc := &hookRecorder{}

	server := NewHTTPServer(
		lc,
		nil,
		slog.New(slog.DiscardHandler),
	)

	if server.Addr != ":8080" || server.IdleTimeout != idleTimeout {
		t.Errorf("unexpected server: %q %v", server.Addr, server.IdleTimeout)
	}
	if len(lc.hooks) != 1 {
		t.Fatalf("got %d hooks, want 1", len(lc.hooks))
	}
	// OnStart is not run: it would bind the real port.
	if err := lc.hooks[0].OnStop(t.Context()); err != nil {
		t.Error(err)
	}
}
