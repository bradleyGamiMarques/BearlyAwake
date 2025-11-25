// File: origin_test.go
package env

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
)

// resetAllowedOriginCache resets the package-level cache between tests.
func resetAllowedOriginCache() {
	allowedOrigin = ""
	allowedOriginOnce = sync.Once{}
}

func TestAllowedOrigin_ReturnsEnvValueAndCaches(t *testing.T) {
	resetAllowedOriginCache()

	const key = "ALLOWED_ORIGIN"
	const first = "https://example.com"
	const second = "https://changed.example.com"

	t.Setenv(key, first)

	got1 := AllowedOrigin()
	if got1 != first {
		t.Fatalf("AllowedOrigin() first call = %q, want %q", got1, first)
	}

	// Change the env var after the first call; the cached value should be used.
	t.Setenv(key, second)

	got2 := AllowedOrigin()
	if got2 != first {
		t.Fatalf("AllowedOrigin() second call = %q, want cached %q", got2, first)
	}
}

func TestAllowedOrigin_ConcurrentAccess(t *testing.T) {
	resetAllowedOriginCache()

	const key = "ALLOWED_ORIGIN"
	const val = "https://concurrent.example.com"

	t.Setenv(key, val)

	var wg sync.WaitGroup
	const goroutines = 5

	results := make(chan string, goroutines)

	for range goroutines {
		wg.Go(func() {
			results <- AllowedOrigin()
		})
	}

	wg.Wait()
	close(results)

	for got := range results {
		if got != val {
			t.Fatalf("AllowedOrigin() concurrent call = %q, want %q", got, val)
		}
	}
}

// originTestEnvWithout returns the current environment with any entry for "key" removed.
func originTestEnvWithout(key string) []string {
	prefix := key + "="
	var filtered []string
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, prefix) {
			continue
		}
		filtered = append(filtered, e)
	}
	return filtered
}

// TestAllowedOrigin_ExitsOnMissingEnv verifies that AllowedOrigin causes the
// process to exit with code 1 when ALLOWED_ORIGIN is completely missing.
func TestAllowedOrigin_ExitsOnMissingEnv(t *testing.T) {
	const key = "ALLOWED_ORIGIN"
	const helperEnv = "GO_WANT_HELPER_PROCESS_ALLOWED_ORIGIN_MISSING"

	if os.Getenv(helperEnv) == "1" {
		// Child process.
		resetAllowedOriginCache()
		_ = os.Unsetenv(key)
		AllowedOrigin()
		// If AllowedOrigin does not call os.Exit, we return and the parent
		// will see exit code 0 (and fail the test).
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestAllowedOrigin_ExitsOnMissingEnv")
	cmd.Env = append(originTestEnvWithout(key), helperEnv+"=1")

	err := cmd.Run()
	if err == nil {
		t.Fatalf("expected non-zero exit code when %s is missing, got nil error", key)
	}

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected *exec.ExitError, got %T: %v", err, err)
	}

	if code := exitErr.ExitCode(); code != 1 {
		t.Fatalf("expected exit code 1 when %s is missing, got %d", key, code)
	}
}

// TestAllowedOrigin_ExitsOnEmptyEnv verifies that AllowedOrigin causes the
// process to exit with code 1 when ALLOWED_ORIGIN is present but empty/whitespace.
func TestAllowedOrigin_ExitsOnEmptyEnv(t *testing.T) {
	const key = "ALLOWED_ORIGIN"
	const helperEnv = "GO_WANT_HELPER_PROCESS_ALLOWED_ORIGIN_EMPTY"

	if os.Getenv(helperEnv) == "1" {
		// Child process.
		resetAllowedOriginCache()
		_ = os.Setenv(key, "   \t\n")
		AllowedOrigin()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestAllowedOrigin_ExitsOnEmptyEnv")
	env := originTestEnvWithout(key)
	env = append(env, helperEnv+"=1", key+"=\t  ")
	cmd.Env = env

	err := cmd.Run()
	if err == nil {
		t.Fatalf("expected non-zero exit code when %s is empty, got nil error", key)
	}

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected *exec.ExitError, got %T: %v", err, err)
	}

	if code := exitErr.ExitCode(); code != 1 {
		t.Fatalf("expected exit code 1 when %s is empty, got %d", key, code)
	}
}
