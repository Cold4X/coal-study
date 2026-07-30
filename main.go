package main

import (
	"coal_company/company"
	"coal_company/http"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const shutdownTimeout = 5 * time.Second

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	company := company.NewCompany(ctx)
	handlers := http.NewHTTPHandlers(company)
	server := http.NewHTTPServer(handlers)

	go func() {
		<-ctx.Done()

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer shutdownCancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			slog.Error("failed to gracefully shut down HTTP server", "error", err)
		}
	}()

	slog.Info("game started")
	if err := server.Run(); err != nil {
		slog.Error("error while running HTTP server", "error", err)
	}
}
