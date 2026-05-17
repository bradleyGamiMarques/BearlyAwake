package autosignin

import (
	"context"
	"strings"
	"testing"
)

// TestLoadOptions pins LoadOptions's contract at Lambda cold-start.
// USER_POOL_ID, CLIENT_ID, and CLIENT_SECRET_ARN must all be set (per
// required.Env's rules) and the AWS config must load. The happy path is
// not unit-tested here because it would issue a real Secrets Manager
// call; cognitosecret.Fetch is covered with mocks in its own package,
// and the integration is verified end-to-end by shell/smoke-auth-routes.sh.
func TestLoadOptions(t *testing.T) {
	const (
		validUserPoolID = "us-east-1_TESTPOOL"
		validClientID   = "5lb8cms2a7di4fntltest11111"
		validSecretARN  = "arn:aws:secretsmanager:us-east-1:123456789012:secret:test-AbCdEf"
	)

	t.Run("missing USER_POOL_ID returns error", func(t *testing.T) {
		t.Setenv("USER_POOL_ID", "")
		t.Setenv("CLIENT_ID", validClientID)
		t.Setenv("CLIENT_SECRET_ARN", validSecretARN)

		_, err := LoadOptions(context.Background())
		if err == nil {
			t.Fatalf("expected an error, got nil")
		}
		if !strings.Contains(err.Error(), "USER_POOL_ID") {
			t.Errorf("expected error to contain 'USER_POOL_ID', got %v", err)
		}
	})

	t.Run("whitespace-only USER_POOL_ID returns error", func(t *testing.T) {
		t.Setenv("USER_POOL_ID", "   ")
		t.Setenv("CLIENT_ID", validClientID)
		t.Setenv("CLIENT_SECRET_ARN", validSecretARN)

		_, err := LoadOptions(context.Background())
		if err == nil {
			t.Fatalf("expected an error, got nil")
		}
		if !strings.Contains(err.Error(), "USER_POOL_ID") {
			t.Errorf("expected error to contain 'USER_POOL_ID', got %v", err)
		}
	})

	t.Run("missing CLIENT_ID returns error", func(t *testing.T) {
		t.Setenv("USER_POOL_ID", validUserPoolID)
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
		t.Setenv("USER_POOL_ID", validUserPoolID)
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
		t.Setenv("USER_POOL_ID", validUserPoolID)
		t.Setenv("CLIENT_ID", validClientID)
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
		t.Setenv("USER_POOL_ID", validUserPoolID)
		t.Setenv("CLIENT_ID", validClientID)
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
		t.Setenv("USER_POOL_ID", validUserPoolID)
		t.Setenv("CLIENT_ID", validClientID)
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
