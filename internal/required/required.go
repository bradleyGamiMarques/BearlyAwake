package required

import (
	"fmt"
	"os"
	"strings"
)

// Env reads an env var that must be set, trimming whitespace and returning
// a clear error naming the missing variable. Whitespace-only values are
// treated as missing so a misconfigured `KEY=" "` fails at cold-start
// instead of producing a confusing downstream error.
func Env(name string) (string, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return "", fmt.Errorf("%s env var is required", name)
	}
	return value, nil
}
