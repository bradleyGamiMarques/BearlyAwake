package confirmsignup

import "testing"

// TestRequiredEnv pins requiredEnv's contract: the variable must be set
// AND non-empty after TrimSpace, and the returned value is trimmed.
// Whitespace-only env values are treated as missing.
func TestRequiredEnv(t *testing.T) {
	t.Skip("TODO")
}

// TestLoadOptions pins LoadOptions's contract at Lambda cold-start:
// CLIENT_ID must be set (per requiredEnv's rules), the AWS config must
// load, and the returned Options must carry both a non-nil Cognito
// client and the trimmed ClientID. Mirror internal/signup/options_test.go.
func TestLoadOptions(t *testing.T) {
	t.Skip("TODO")
}
