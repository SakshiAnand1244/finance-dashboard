// Package utility provides typed helpers for reading environment variables.
// Each function takes a key and a fallback value — if the env var is unset
// or empty, the fallback is returned. This keeps config.Load() clean and
// avoids scattered os.Getenv calls throughout the codebase.
package utility

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// GetEnv returns the environment variable value, or fallback if not set.
func GetEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// GetEnvInt parses the env var as an integer. Falls back if missing or unparseable.
func GetEnvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return fallback
}

// GetEnvDuration parses the env var as a Go duration string (e.g. "15m", "1h").
func GetEnvDuration(key string, fallback time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return fallback
}

// GetEnvSlice splits the env var by comma into a string slice.
func GetEnvSlice(key string, fallback []string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}
	return fallback
}

// GetEnvBool parses the env var as a boolean ("true", "1", "yes" all work).
func GetEnvBool(key string, fallback bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return fallback
}
