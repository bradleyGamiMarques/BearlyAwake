package helloworld

import (
	"context"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

// NOTE: This test assumes the env variable ALLOWED_ORIGIN is set
func TestHandler(t *testing.T) {

	const wantOrigin = "https://bearlyawake.io"
	ctx := context.Background()
	event := events.APIGatewayV2HTTPRequest{}

	resp, err := Handler(ctx, event)
	if err != nil {
		t.Fatalf("Handler() returned an unexpected error: %v", err)
	}

	t.Run("status and body", func(t *testing.T) {
		if resp.StatusCode != http.StatusOK {
			t.Errorf("StatusCode = %d, want %d", resp.StatusCode, http.StatusOK)
		}

		const wantBody = `{"message": "Hello World!"}`
		if resp.Body != wantBody {
			t.Errorf("Body = %q, want %q", resp.Body, wantBody)
		}
	})

	t.Run("headers", func(t *testing.T) {
		tests := []struct {
			name string
			key  string
			want string
		}{
			{
				name: "content type",
				key:  "Content-Type",
				want: "application/json",
			},
			{
				name: "content language",
				key:  "Content-Language",
				want: "en",
			},
			{
				name: "access control allow origin",
				key:  "Access-Control-Allow-Origin",
				want: wantOrigin,
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				got, ok := resp.Headers[tc.key]
				if !ok {
					t.Fatalf("Headers[%q] missing", tc.key)
				}
				if got != tc.want {
					t.Errorf("Headers[%q] = %q, want %q", tc.key, got, tc.want)
				}
			})
		}
	})

	t.Run("multi value headers", func(t *testing.T) {
		type multiExpect struct {
			name string
			key  string
			want []string
		}

		tests := []multiExpect{
			{
				name: "allowed methods",
				key:  "Access-Control-Allow-Methods",
				want: []string{"GET", "OPTIONS"},
			},
			{
				name: "allowed headers",
				key:  "Access-Control-Allow-Headers",
				want: []string{"Content-Type", "Authorization"},
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				got, ok := resp.MultiValueHeaders[tc.key]
				if !ok {
					t.Fatalf("MultiValueHeaders[%q] missing", tc.key)
				}
				if len(got) != len(tc.want) {
					t.Fatalf("MultiValueHeaders[%q] len = %d, want %d", tc.key, len(got), len(tc.want))
				}
				for i := range tc.want {
					if got[i] != tc.want[i] {
						t.Errorf("MultiValueHeaders[%q][%d] = %q, want %q", tc.key, i, got[i], tc.want[i])
					}
				}
			})
		}
	})
	t.Run("is base64 encoded flag", func(t *testing.T) {
		if resp.IsBase64Encoded {
			t.Errorf("IsBase64Encoded = true, want false")
		}
	})
}
