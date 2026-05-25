package bootstrap

import (
	"context"
	"strings"
	"testing"
)

func TestNewAppSkipsOptionalResourcesWhenDisabled(t *testing.T) {
	app, err := NewApp(context.Background(), Config{})
	if err != nil {
		t.Fatalf("expected app to bootstrap, got error %v", err)
	}

	if app.Server == nil {
		t.Fatal("expected server to be configured")
	}

	if len(app.resources) != 0 {
		t.Fatalf("expected no optional resources, got %d", len(app.resources))
	}
}

func TestNewAppReturnsErrorWhenEnabledResourceIsNotImplemented(t *testing.T) {
	_, err := NewApp(context.Background(), Config{
		Database: DatabaseConfig{
			Enabled: true,
			URL:     "postgres://localhost/app",
		},
	})

	if err == nil {
		t.Fatal("expected database bootstrap error")
	}

	if !strings.Contains(err.Error(), "database bootstrap is enabled but not implemented yet") {
		t.Fatalf("expected not implemented error, got %v", err)
	}
}
