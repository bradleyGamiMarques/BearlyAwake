package confirmsignup

import (
	"context"
	"strings"
	"testing"
)

// TestRequiredEnv pins requiredEnv's contract: the variable must be set
// AND non-empty after TrimSpace, and the returned value is trimmed.
// Whitespace-only env values are treated as missing.
func TestRequiredEnv(t *testing.T) {
	const envName = "TEST_REQUIRED_ENV_VAR"

	cases := []struct {
		name    string
		value   string
		wantVal string
		wantErr bool
	}{
		{
			name:    "empty string returns error",
			value:   "",
			wantErr: true,
		},
		{
			name:    "whitespace-only returns error",
			value:   " ",
			wantErr: true,
		},
		{
			name:    "plain value returned as-is",
			value:   "5lb8cms2a7di4fntltest11111",
			wantVal: "5lb8cms2a7di4fntltest11111",
		},
		{
			name:    "surrounding whitespace is trimmed",
			value:   "   5lb8cms2a7di4fntltest11111   ",
			wantVal: "5lb8cms2a7di4fntltest11111",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(envName, tc.value)

			got, err := requiredEnv(envName)
			if tc.wantErr {
				if err == nil {
					t.Errorf("requiredEnv(%q) err = nil, want error", tc.value)
				}
				return
			}
			if err != nil {
				t.Fatalf("requiredEnv(%q): %v", tc.value, err)
			}
			if got != tc.wantVal {
				t.Errorf("requiredEnv(%q) = %q, want %q", tc.value, got, tc.wantVal)
			}
		})
	}
}

// TestLoadOptions pins LoadOptions's contract at Lambda cold-start.
// CLIENT_ID and CLIENT_SECRET_ARN must both be set (per requiredEnv's
// rules) and the AWS config must load. The happy path is not unit-
// tested here because it would issue a real Secrets Manager call;
// cognitosecret.Fetch is covered with mocks in its own package, and
// the integration is verified end-to-end by shell/smoke-auth-routes.sh.
func TestLoadOptions(t *testing.T) {
	const validSecretARN = "arn:aws:secretsmanager:us-east-1:123456789012:secret:test-AbCdEf"

	t.Run("missing CLIENT_ID returns error", func(t *testing.T) {
		t.Setenv("CLIENT_ID", "")
		t.Setenv("CLIENT_SECRET_ARN", validSecretARN)

		_, err := LoadOptions(context.Background())
		if err == nil {
			t.Fatalf("expected an error, got nil")
		}
		if !strings.Contains(err.Error(), "CLIENT_ID") {
			t.Errorf("expected error to contain 'CLIENT_ID', got %v", err)
		}
	})

	t.Run("whitespace-only CLIENT_ID returns error", func(t *testing.T) {
		t.Setenv("CLIENT_ID", "   ")
		t.Setenv("CLIENT_SECRET_ARN", validSecretARN)

		_, err := LoadOptions(context.Background())
		if err == nil {
			t.Fatalf("expected an error, got nil")
		}
		if !strings.Contains(err.Error(), "CLIENT_ID") {
			t.Errorf("expected error to contain 'CLIENT_ID', got %v", err)
		}
	})

	t.Run("missing CLIENT_SECRET_ARN returns error", func(t *testing.T) {
		t.Setenv("CLIENT_ID", "5lb8cms2a7di4fntltest11111")
		t.Setenv("CLIENT_SECRET_ARN", "")

		_, err := LoadOptions(context.Background())
		if err == nil {
			t.Fatalf("expected an error, got nil")
		}
		if !strings.Contains(err.Error(), "CLIENT_SECRET_ARN") {
			t.Errorf("expected error to contain 'CLIENT_SECRET_ARN', got %v", err)
		}
	})

	t.Run("whitespace-only CLIENT_SECRET_ARN returns error", func(t *testing.T) {
		t.Setenv("CLIENT_ID", "5lb8cms2a7di4fntltest11111")
		t.Setenv("CLIENT_SECRET_ARN", "   ")

		_, err := LoadOptions(context.Background())
		if err == nil {
			t.Fatalf("expected an error, got nil")
		}
		if !strings.Contains(err.Error(), "CLIENT_SECRET_ARN") {
			t.Errorf("expected error to contain 'CLIENT_SECRET_ARN', got %v", err)
		}
	})

	t.Run("aws config load failure surfaces wrapped error", func(t *testing.T) {
		t.Setenv("CLIENT_ID", "5lb8cms2a7di4fntltest11111")
		t.Setenv("CLIENT_SECRET_ARN", validSecretARN)
		t.Setenv("AWS_PROFILE", "NON_EXISTENT_TEST_PROFILE")

		_, err := LoadOptions(context.Background())
		if err == nil {
			t.Fatalf("expected an error, got nil")
		}
		if !strings.Contains(err.Error(), "load aws config") {
			t.Errorf("expected error to wrap with 'load aws config', got %v", err)
		}
	})
}
