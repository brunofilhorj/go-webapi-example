package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/brunofilhorj/go-webapi-example/internal/bootstrap"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	ctx := context.Background()
	app, err := bootstrap.NewApp(ctx, bootstrap.LoadConfig())
	if err != nil {
		slog.Error("failed to bootstrap app", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := app.Shutdown(context.Background()); err != nil {
			slog.Error("failed to shutdown app resources", "error", err)
		}
	}()

	slog.Info("server running", "addr", app.Server.Addr())

	if err := app.Run(); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}

	slog.Info("server stopped")
}
