package env

import (
	"os"
	"strconv"
)

const ServiceName = "goph-profile"
const Version = "1.0.0"

// Get returns the value of the environment variable or fallback if unset or empty.
func Get(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// GetBool parses the environment variable as a bool or returns fallback.
func GetBool(key string, fallback bool) bool {
	if v, ok := os.LookupEnv(key); ok {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}
