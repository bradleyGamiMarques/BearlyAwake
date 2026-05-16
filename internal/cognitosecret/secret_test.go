package cognitosecret

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

// testARN is a synthetic Secrets Manager ARN used by the Fetch tests.
// No AWS call ever happens — the string only flows through the mock —
// but the shape is the real one for two reasons. First, it documents
// what a Secrets Manager ARN actually looks like (region, then AWS's
// reserved documentation account id 123456789012, then
// secret:<name>-<6 random chars> which Secrets Manager auto-appends on
// every secret). Second, the long distinctive form keeps the
// "error must contain the ARN" assertion in TestFetch_ErrorPaths from
// passing spuriously when an unrelated error message happens to
// contain the substring "arn".
const testARN = "arn:aws:secretsmanager:us-east-1:123456789012:secret:test-AbCdEf"

// mockSecretsManager is a hand-written test double satisfying
// SecretsManagerAPI. GetSecretValueFn lets each test case decide what
// the SDK call returns.
type mockSecretsManager struct {
	GetSecretValueFn func(ctx context.Context, in *secretsmanager.GetSecretValueInput) (*secretsmanager.GetSecretValueOutput, error)
}

func (m *mockSecretsManager) GetSecretValue(ctx context.Context, in *secretsmanager.GetSecretValueInput, _ ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error) {
	return m.GetSecretValueFn(ctx, in)
}

// TestHash pins Hash against an HMAC computed independently with
// openssl, so a refactor that changes the byte ordering, key/message
// split, or base64 alphabet fails loudly instead of being caught only
// when Cognito rejects the request with the opaque "Unable to verify
// secret hash for client …" error.
//
// Reference value generated with:
//
//	echo -n "alice@example.comabcdef1234567890" | \
//	  openssl dgst -sha256 -hmac "swordfish" -binary | base64
func TestHash(t *testing.T) {
	const (
		username     = "alice@example.com"
		clientID     = "abcdef1234567890"
		clientSecret = "swordfish"
		want         = "HgRS6XEMiw6Rf0Ri5tK4oV67wvGTCYiqwIM1ImXJeVM="
	)
	if got := Hash(username, clientID, clientSecret); got != want {
		t.Errorf("Hash(%q, %q, %q) = %q, want %q", username, clientID, clientSecret, got, want)
	}
}

// TestHash_MessageOrder guards the gotcha that the HMAC message is
// (username + clientID), not (clientID + username). The two orderings
// produce different hashes whenever the inputs differ in length, so
// swapping the arguments must change the output. If this test ever
// passes by accident, it means the two strings happen to compare equal
// in both orderings, which is fine — pick new inputs.
func TestHash_MessageOrder(t *testing.T) {
	const clientSecret = "swordfish"
	a := Hash("alice", "client123", clientSecret)
	b := Hash("client123", "alice", clientSecret)
	if a == b {
		t.Fatalf("Hash treated (username + clientID) and (clientID + username) as equal: %q", a)
	}
}

// TestHash_SecretIsKey guards that the secret is used as the HMAC key,
// not folded into the message. Changing only the secret (keeping
// username+clientID identical) must change the output; if it doesn't,
// the secret is being ignored or appended to the message.
func TestHash_SecretIsKey(t *testing.T) {
	const (
		username = "alice@example.com"
		clientID = "abcdef1234567890"
	)
	a := Hash(username, clientID, "swordfish")
	b := Hash(username, clientID, "different-secret")
	if a == b {
		t.Fatalf("Hash produced identical output for different secrets: %q", a)
	}
}

func TestFetch_Success(t *testing.T) {
	const want = "secret-value"
	mock := &mockSecretsManager{
		GetSecretValueFn: func(_ context.Context, in *secretsmanager.GetSecretValueInput) (*secretsmanager.GetSecretValueOutput, error) {
			if got, want := aws.ToString(in.SecretId), testARN; got != want {
				t.Errorf("SecretId = %q, want %q", got, want)
			}
			return &secretsmanager.GetSecretValueOutput{SecretString: aws.String("  " + want + "  ")}, nil
		},
	}

	got, err := Fetch(context.Background(), mock, testARN)
	if err != nil {
		t.Fatalf("Fetch err = %v, want nil", err)
	}
	if got != want {
		t.Errorf("Fetch = %q, want %q (trimmed)", got, want)
	}
}

func TestFetch_ErrorPaths(t *testing.T) {
	cases := []struct {
		name string
		out  *secretsmanager.GetSecretValueOutput
		err  error
	}{
		{
			name: "SDK error",
			err:  errors.New("ResourceNotFoundException"),
		},
		{
			name: "nil SecretString",
			out:  &secretsmanager.GetSecretValueOutput{SecretString: nil},
		},
		{
			name: "whitespace-only SecretString",
			out:  &secretsmanager.GetSecretValueOutput{SecretString: aws.String("   \t\n  ")},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockSecretsManager{
				GetSecretValueFn: func(context.Context, *secretsmanager.GetSecretValueInput) (*secretsmanager.GetSecretValueOutput, error) {
					return tc.out, tc.err
				},
			}

			got, err := Fetch(context.Background(), mock, testARN)
			if err == nil {
				t.Fatalf("Fetch err = nil, want error; value = %q", got)
			}
			if !strings.Contains(err.Error(), testARN) {
				t.Errorf("Fetch err = %v, want error containing ARN %q so CloudWatch lines are self-diagnosing", err, testARN)
			}
		})
	}
}
