package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	nethttp "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/config"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/container"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database"
	infrahttp "github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/http"
)

const (
	connectWindow   = 30 * time.Second
	connectInterval = time.Second
)

func main() {
	os.Exit(run())
}

func run() int {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("configuration failed", "error", err.Error())
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	db, err := database.Connect(ctx, cfg.DatabaseURL, logger, connectWindow, connectInterval)
	if err != nil {
		logger.Error("database connection failed", "error", err.Error())
		return 1
	}
	defer db.Close()

	if err := database.Migrate(cfg.DatabaseURL); err != nil {
		logger.Error("migration failed", "error", err.Error())
		return 1
	}

	server := container.InitializeServer(cfg, db, logger)
	listener, err := net.Listen("tcp", server.Addr())
	if err != nil {
		logger.Error("listen failed", "error", err.Error())
		return 1
	}
	logger.Info("listening", "addr", listener.Addr().String())

	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()

	select {
	case err := <-served:
		logger.Error("server stopped", "error", err.Error())
		return 1
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), infrahttp.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown failed", "error", err.Error())
		return 1
	}
	if err := <-served; err != nil && !errors.Is(err, nethttp.ErrServerClosed) {
		logger.Error("server stopped", "error", err.Error())
		return 1
	}
	logger.Info("stopped")
	return 0
}
