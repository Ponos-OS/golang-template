package logging_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/goleak"

	"github.com/kasir-barati/base/internal/logging"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

func ids() (trace.TraceID, trace.SpanID) {
	return trace.TraceID{1}, trace.SpanID{2}
}

func spanContext(ctx context.Context) context.Context {
	traceID, spanID := ids()

	return trace.ContextWithSpanContext(
		ctx,
		trace.NewSpanContext(trace.SpanContextConfig{
			TraceID: traceID,
			SpanID:  spanID,
		}),
	)
}

func assertContains(t *testing.T, got string, wants ...string) {
	t.Helper()

	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("output should contain %q: %s", want, got)
		}
	}
}

func TestNewAddsTraceContext(t *testing.T) {
	var out bytes.Buffer
	traceID, spanID := ids()

	logging.New(&out).InfoContext(spanContext(t.Context()), "hello")

	assertContains(
		t,
		out.String(),
		"msg=hello",
		logging.KeyTraceID+"="+traceID.String(),
		logging.KeySpanID+"="+spanID.String(),
	)
}

func TestNewWithoutSpanOmitsTraceContext(t *testing.T) {
	var out bytes.Buffer

	logging.New(&out).InfoContext(t.Context(), "hello")

	got := out.String()
	assertContains(t, got, "msg=hello")
	if strings.Contains(got, logging.KeyTraceID) ||
		strings.Contains(got, logging.KeySpanID) {
		t.Errorf("output should not contain trace context: %s", got)
	}
}

func TestNewIgnoresNilHandlers(t *testing.T) {
	var out bytes.Buffer

	logging.New(&out, nil).InfoContext(t.Context(), "hello")

	assertContains(t, out.String(), "msg=hello")
}

func TestNewFansOutToExtraHandlers(t *testing.T) {
	var out, extra bytes.Buffer
	logger := logging.New(&out, nil, slog.NewJSONHandler(&extra, nil))

	logger.InfoContext(t.Context(), "hello")

	assertContains(t, out.String(), "msg=hello")
	assertContains(t, extra.String(), `"msg":"hello"`)
}

func TestDerivedLoggersKeepTraceContext(t *testing.T) {
	tests := map[string]func(*slog.Logger) *slog.Logger{
		"with attributes": func(l *slog.Logger) *slog.Logger {
			return l.With(slog.String(logging.KeyPath, "/test"))
		},
		"with group": func(l *slog.Logger) *slog.Logger {
			return l.WithGroup("group")
		},
	}
	for name, derive := range tests {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			traceID, spanID := ids()

			derive(logging.New(&out)).
				InfoContext(spanContext(t.Context()), "hello")

			assertContains(t, out.String(), traceID.String(), spanID.String())
		})
	}
}
