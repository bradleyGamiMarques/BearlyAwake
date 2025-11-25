// Package env provides helper functions for handling environment variables.
package env

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// ValidateNotEmpty ensures the environment variable is present and
// non-empty after trimming.
// It returns an error if the variable is unset or empty.
func ValidateNotEmpty(key, val string, ok bool) (string, error) {
	if !ok {
		return "", fmt.Errorf("%s is not set", key)
	}

	val = strings.TrimSpace(val)
	if val == "" {
		return "", fmt.Errorf("%s is empty", key)
	}

	return val, nil
}

// GetEnvOrExit returns the value of a required environment variable
// and terminates the process if it is missing or empty.
func GetEnvOrExit(key string) string {
	val, ok := os.LookupEnv(key)
	validated, err := ValidateNotEmpty(key, val, ok)
	if err != nil {
		slog.LogAttrs(context.Background(), slog.LevelError,
			"required environment variable invalid",
			slog.String("key", key),
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}
	return validated
}
