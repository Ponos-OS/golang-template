package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kasir-barati/base/internal/logging"
)

func TestRequestLogger(t *testing.T) {
	tests := map[string]struct {
		handler http.HandlerFunc
		status  int
		bytes   int
	}{
		"explicit status": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusTeapot)
			},
			status: http.StatusTeapot,
		},
		"body only": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				if _, err := w.Write([]byte("hello")); err != nil {
					panic(err)
				}
			},
			status: http.StatusOK,
			bytes:  5,
		},
		"nothing written": {
			handler: func(_ http.ResponseWriter, _ *http.Request) {},
			status:  http.StatusOK,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&out, nil))
			req := httptest.NewRequestWithContext(
				t.Context(), http.MethodPost, "/things", http.NoBody,
			)

			requestLogger(logger)(tt.handler).
				ServeHTTP(httptest.NewRecorder(), req)

			var record map[string]any
			if err := json.Unmarshal(out.Bytes(), &record); err != nil {
				t.Fatalf("expected one log record: %v: %s", err, out.String())
			}
			want := map[string]any{
				logging.KeyMethod: http.MethodPost,
				logging.KeyPath:   "/things",
				logging.KeyStatus: float64(tt.status),
				logging.KeyBytes:  float64(tt.bytes),
			}
			for key, value := range want {
				if record[key] != value {
					t.Errorf("%s: got %v, want %v", key, record[key], value)
				}
			}
		})
	}
}
