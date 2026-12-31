package utils

import (
	"log/slog"
	"os"
	"time"
)

// Fail logs the message and exits with code 1.
func Fail(msg string, args ...any) {
	slog.Error(msg, args...)
	os.Exit(1)
}

func Timestamp(timeText string) time.Time {
	return TimestampFormat(time.RFC3339, timeText)
}

func TimestampFormat(format string, timeText string) time.Time {
	result, err := time.Parse(format, timeText)
	if err != nil {
		Fail("bad timestamp", "format", format, "error", err)
	}

	return result
}
