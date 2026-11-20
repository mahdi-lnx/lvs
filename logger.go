package main

import (
	"log/slog"
	"os"
)

// newAppLogger creates a new app logger
//
// verbose defines weather a verbose logger is needed
func newAppLogger(verbose bool) *slog.Logger {

	opts := slog.HandlerOptions{
		Level: slog.LevelInfo,
	}

	if verbose {
		opts.Level = slog.LevelDebug
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, &opts))

	return logger
}
