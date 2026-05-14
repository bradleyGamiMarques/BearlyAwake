package signup

import "testing"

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
			value:   "   TODO   ",
			wantVal: "TODO",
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
