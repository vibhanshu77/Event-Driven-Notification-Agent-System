package logger

import (
	"context"
	"log/slog"
	"notification-agent/internal/telemetry"
	"os"
)

var Log *slog.Logger

func Init() {
	jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})

	handler := &TelemetryHandler{Handler: jsonHandler}
	Log = slog.New(handler)
	slog.SetDefault(Log)
}

type TelemetryHandler struct {
	slog.Handler
}

func (h *TelemetryHandler) Handle(ctx context.Context, r slog.Record) error {
	if r.Level >= slog.LevelWarn {
		telemetry.TrackTrace(r.Message, r.Level.String())
	}
	return h.Handler.Handle(ctx, r)
}
