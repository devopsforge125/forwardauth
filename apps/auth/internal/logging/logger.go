package logging

import (
    "log/slog"
    "os"
)

var L = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{AddSource: false}))

func Init(json bool) {
    if json {
        L = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{AddSource: false}))
    } else {
        L = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{AddSource: false}))
    }
}

