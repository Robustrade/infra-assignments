// Structured logger construction. Every log line the service emits is JSON on
// stdout so that a container log collector can parse it without a regex; the
// level comes from LOG_LEVEL and falls back to INFO for any unrecognised value
// rather than failing startup over a logging setting.

package logging

import (
	"log/slog"
	"os"
	"strings"
)

func New(level string) *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: parseLevel(level)})

	return slog.New(handler)
}

func parseLevel(level string) slog.Level {
	switch strings.ToUpper(strings.TrimSpace(level)) {
	case "DEBUG":
		return slog.LevelDebug
	case "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
