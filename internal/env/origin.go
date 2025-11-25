package env

import "sync"

var (
	allowedOriginOnce sync.Once
	allowedOrigin     string
)

// AllowedOrigin returns the cached value of the ALLOWED_ORIGIN environment
// variable. It reads from the environment only once per process using
// GetEnvOrExit, so it will still exit if ALLOWED_ORIGIN is missing, but only
// when first accessed, not at import time.
func AllowedOrigin() string {
	allowedOriginOnce.Do(func() {
		allowedOrigin = GetEnvOrExit("ALLOWED_ORIGIN")
	})
	return allowedOrigin
}
