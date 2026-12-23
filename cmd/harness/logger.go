package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"
)

func initLogger() func() {
	debugOn := os.Getenv("DEBUG") == "1" || os.Getenv("DEBUG") == "true"
	logPath := os.Getenv("DEBUG_LOG")
	if !debugOn && logPath == "" {
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))
		return func() {}
	}

	if logPath == "" {
		logPath = "harness-debug.log"
	}

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open debug log %s: %v\n", logPath, err)
		slog.SetDefault(slog.New(&prettyHandler{w: os.Stderr, level: slog.LevelDebug}))
		return func() {}
	}

	slog.SetDefault(slog.New(&prettyHandler{w: f, level: slog.LevelDebug}))
	return func() { _ = f.Close() }
}

type prettyHandler struct {
	w     io.Writer
	level slog.Level
}

func (h *prettyHandler) Enabled(_ context.Context, l slog.Level) bool {
	return l >= h.level
}

func (h *prettyHandler) Handle(_ context.Context, r slog.Record) error {
	_, err := fmt.Fprintf(h.w, "=== %s [%s] ===\n%s\n\n", r.Time.Format(time.RFC3339), r.Level, r.Message)
	return err
}

func (h *prettyHandler) WithAttrs(_ []slog.Attr) slog.Handler { return h }
func (h *prettyHandler) WithGroup(_ string) slog.Handler      { return h }
