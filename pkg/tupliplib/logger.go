package tupliplib

import (
	"log/slog"
)

var logger = slog.New(slog.DiscardHandler)

// UseLogger sets a custom Logger for the package. By default, nothing is logged.
func UseLogger(newLogger *slog.Logger) {
	logger = newLogger
}
