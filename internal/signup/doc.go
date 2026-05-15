// Package signup implements the sign-up Lambda's HTTP handler. It maps a
// single API Gateway route — POST /v1/auth/sign-up — to AWS Cognito's
// SignUp API.
//
// # Architecture: one Lambda per route
//
// This package is one of several being carved out of the auth-api
// monolith in internal/auth. Each route is becoming its own Lambda so we
// can scope IAM permissions per operation (this Lambda's role grants only
// cognito-idp:SignUp), and so cold-start cost scales with the
// just-invoked route rather than the union of every auth call.
//
// Layout mirrors aws-sdk-go-v2's per-service convention:
//
//   - signup.SignUp is the operation (analogous to *Client.SignUp).
//   - Options + LoadOptions construct cold-start state (analogous to the
//     SDK's Options struct).
//   - Handler + NewHandler wrap the operation in the Lambda runtime.
//   - signup/types is the wire-shape sub-package (SignUpInput,
//     SignUpOutput, Error, ErrorCode).
//
// Validation runs before SignUp is called; errors from SignUp are
// translated to wire form by mapCognitoError in handler.go.
package signup
