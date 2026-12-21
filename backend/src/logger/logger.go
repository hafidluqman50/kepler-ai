package logger

import (
    "log/slog"
    "os"
)

func Setup() {
    handler := slog.Handler(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
    if os.Getenv("APP_ENV") == "production" {
        handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
    }

    slog.SetDefault(slog.New(handler))
}
