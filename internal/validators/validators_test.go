package validators

import "testing"

// TestIsValidEmail pins the email regex contract that must stay in sync
// with apps/web/lib/auth-email-policy.ts. Fill in inputs and add cases
// as the regex grows new requirements.
func TestIsValidEmail(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "simple valid address", input: "no-reply@bearlyawake.io", want: true},
		{name: "plus addressing", input: "no-reply+marketing@bearlyawake.io", want: true},
		{name: "dotted local part", input: "no.reply@bearlyawake.io", want: true},
		{name: "single-character local part", input: "n@bearlyawake.io", want: true},
		{name: "backtick in local part (WHATWG allows)", input: "`no-reply@bearlyawake.io", want: true},
		{name: "subdomain in domain part", input: "no-reply@mail.bearlyawake.io", want: true},

		{name: "missing @", input: "no-replybearlyawake.io", want: false},
		{name: "missing TLD (WHATWG allows single-label domains)", input: "no-reply@bearlyawake", want: true},
		{name: "leading dot in local part (WHATWG allows)", input: ".no-reply@bearlyawake.io", want: true},
		{name: "trailing dot in domain", input: "no-reply@bearlyawake.io.", want: false},
		{name: "space in local part", input: "no -reply@bearlyawake.io", want: false},
		{name: "empty string", input: "", want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got, want := IsValidEmail(tc.input), tc.want; got != want {
				t.Errorf("IsValidEmail(%q) = %t, want %t", tc.input, got, want)
			}
		})
	}
}
