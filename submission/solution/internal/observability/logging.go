package observability

import (
	"log/slog"
	"os"
	"strings"
)

// NewLogger returns a JSON structured logger at the given level. Unknown
// levels fall back to INFO. JSON is used so logs are machine-parseable by any
// aggregator (Loki, CloudWatch, ELK, …) without extra configuration.
func NewLogger(level string) *slog.Logger {
	var lvl slog.Level
	switch strings.ToUpper(strings.TrimSpace(level)) {
	case "DEBUG":
		lvl = slog.LevelDebug
	case "WARN":
		lvl = slog.LevelWarn
	case "ERROR":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})
	return slog.New(handler)
}
