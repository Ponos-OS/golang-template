package main

import (
	"testing"

	"go.uber.org/fx/fxtest"

	"github.com/kasir-barati/base/internal/config"
)

func TestDatabaseProviderUnreachable(t *testing.T) {
	// Nothing listens on port 1, so no database is needed.
	cfg := &config.Config{
		DatabaseURL: "postgres://u:p@127.0.0.1:1/db?sslmode=disable",
	}

	db, err := DatabaseProvider(fxtest.NewLifecycle(t), cfg)
	if err == nil {
		t.Fatal("expected a connection error")
	}
	if db != nil {
		t.Error("expected no database handle")
	}
}
