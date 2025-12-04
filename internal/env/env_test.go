package env

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestValidateNotEmpty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		key     string
		val     string
		ok      bool
		want    string
		wantErr string
	}{
		{
			name:    "missing env var",
			key:     "MISSING_KEY",
			ok:      false,
			want:    "",
			wantErr: "MISSING_KEY is not set",
		},
		{
			name:    "empty after trim",
			key:     "EMPTY_KEY",
			val:     "   \t\n",
			ok:      true,
			want:    "",
			wantErr: "EMPTY_KEY is empty",
		},
		{
			name:    "valid and trimmed",
			key:     "VALID_KEY",
			val:     "  value  ",
			ok:      true,
			want:    "value",
			wantErr: "",
		},
		{
			name:    "valid without extra whitespace",
			key:     "VALID_KEY_NO_TRIM",
			val:     "value",
			ok:      true,
			want:    "value",
			wantErr: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ValidateNotEmpty(tt.key, tt.val, tt.ok)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidateNotEmpty(%q, %q, %v) unexpected error: %v", tt.key, tt.val, tt.ok, err)
				}
				if got != tt.want {
					t.Fatalf("ValidateNotEmpty(%q, %q, %v) = %q, want %q", tt.key, tt.val, tt.ok, got, tt.want)
				}
				return
			}

			if err == nil {
				t.Fatalf("ValidateNotEmpty(%q, %q, %v) expected error %q, got nil", tt.key, tt.val, tt.ok, tt.wantErr)
			}
			if err.Error() != tt.wantErr {
				t.Fatalf("ValidateNotEmpty(%q, %q, %v) error = %q, want %q", tt.key, tt.val, tt.ok, err.Error(), tt.wantErr)
			}
			if got != "" {
				t.Fatalf("ValidateNotEmpty(%q, %q, %v) value = %q, want empty string on error", tt.key, tt.val, tt.ok, got)
			}
		})
	}
}

func TestGetEnvOrExit_ReturnsValue(t *testing.T) {
	const key = "TEST_GETENVOREXIT_OK"

	// Ensure we don't inherit any existing value.
	t.Setenv(key, "  some-value  ")

	got := GetEnvOrExit(key)
	want := "some-value"

	if got != want {
		t.Fatalf("GetEnvOrExit(%q) = %q, want %q", key, got, want)
	}
}

// envWithout returns the current environment with any entry for "key" removed.
func envWithout(key string) []string {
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

// TestGetEnvOrExit_ExitsOnMissingEnv verifies that GetEnvOrExit calls os.Exit(1)
// when the environment variable is completely missing.
func TestGetEnvOrExit_ExitsOnMissingEnv(t *testing.T) {
	const key = "TEST_GETENVOREXIT_MISSING"
	const helperEnv = "GO_WANT_HELPER_PROCESS"

	if os.Getenv(helperEnv) == "1" {
		// Child process: key should not be set.
		_ = os.Unsetenv(key)
		GetEnvOrExit(key)
		// If GetEnvOrExit does not exit, we reach here and the test in the
		// parent will see an exit code of 0 (failure).
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestGetEnvOrExit_ExitsOnMissingEnv")
	cmd.Env = append(envWithout(key), helperEnv+"=1")

	err := cmd.Run()
	if err == nil {
		t.Fatalf("expected non-zero exit code when env var is missing, got nil error")
	}

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected *exec.ExitError, got %T: %v", err, err)
	}

	if code := exitErr.ExitCode(); code != 1 {
		t.Fatalf("expected exit code 1 when env var is missing, got %d", code)
	}
}

// TestGetEnvOrExit_ExitsOnEmptyEnv verifies that GetEnvOrExit calls os.Exit(1)
// when the environment variable is present but empty (after trimming).
func TestGetEnvOrExit_ExitsOnEmptyEnv(t *testing.T) {
	const key = "TEST_GETENVOREXIT_EMPTY"
	const helperEnv = "GO_WANT_HELPER_PROCESS"

	if os.Getenv(helperEnv) == "1" {
		// Child process: env var is present but only whitespace.
		_ = os.Setenv(key, "   \t\n")
		GetEnvOrExit(key)
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestGetEnvOrExit_ExitsOnEmptyEnv")
	env := envWithout(key)
	env = append(env, helperEnv+"=1", key+"=\t  ")
	cmd.Env = env

	err := cmd.Run()
	if err == nil {
		t.Fatalf("expected non-zero exit code when env var is empty, got nil error")
	}

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected *exec.ExitError, got %T: %v", err, err)
	}

	if code := exitErr.ExitCode(); code != 1 {
		t.Fatalf("expected exit code 1 when env var is empty, got %d", code)
	}
}
