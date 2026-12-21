package app

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/config"
    "github.com/hafidluqman50/keplerai-backend/src/logger"
    "log/slog"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
)

func Run() {
    logger.Setup()
    router, cleanup, err := buildHandler()
    if err != nil {
        slog.Error("app: bootstrap failed", "error", err)
        os.Exit(1)
    }

    defer cleanup()

    address := config.GetEnv("LISTEN_ADDR")
    if port := config.GetEnv("PORT"); port != "" {
        address = ":" + port
    }

    if address == "" {
        address = ":8080"
    }

    server := &http.Server{
        Addr: address,
        Handler: router,
        ReadHeaderTimeout: 5 * time.Second,
        WriteTimeout: 5 * time.Minute,
    }

    go func() {
        slog.Info("app: listening", "address", address)
        if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            slog.Error("app: server stopped", "error", err)
            os.Exit(1)
        }
    }()

    signals := make(chan os.Signal, 1)
    signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
    <-signals

    slog.Info("app: shutting down")
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := server.Shutdown(ctx); err != nil {
        slog.Error("app: shutdown failed", "error", err)
    }
}
