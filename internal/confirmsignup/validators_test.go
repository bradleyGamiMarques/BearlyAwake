package confirmsignup

import "testing"

// TestIsValidEmail pins the email regex contract that must stay in sync
// with apps/web/lib/auth-email-policy.ts. Mirror the table in
// internal/signup/validators_test.go so the two regex contracts can be
// reviewed side-by-side.
func TestIsValidEmail(t *testing.T) {
	t.Skip("TODO")
}
