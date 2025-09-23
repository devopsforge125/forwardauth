package logging

import (
    "log/slog"
    "os"
)

var L = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{AddSource: false}))

