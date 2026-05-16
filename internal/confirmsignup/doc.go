// Package confirmsignup implements the confirm-sign-up Lambda's HTTP
// handler. It maps a single API Gateway route —
// POST /v1/auth/confirm-sign-up — to AWS Cognito's ConfirmSignUp API.
//
// # Architecture: one Lambda per route
//
// This package is one of several being carved out of the auth-api
// monolith in internal/auth. Each route is becoming its own Lambda so we
// can scope IAM permissions per operation (this Lambda's role grants only
// cognito-idp:ConfirmSignUp), and so cold-start cost scales with the
// just-invoked route rather than the union of every auth call.
//
// Layout mirrors aws-sdk-go-v2's per-service convention:
//
//   - confirmsignup.ConfirmSignUp is the operation (analogous to
//     *Client.ConfirmSignUp).
//   - Options + LoadOptions construct cold-start state (analogous to the
//     SDK's Options struct).
//   - Handler + NewHandler wrap the operation in the Lambda runtime.
//   - confirmsignup/types is the wire-shape sub-package
//     (ConfirmSignUpInput, ConfirmSignUpOutput, Error, ErrorCode).
//
// Validation runs before ConfirmSignUp is called; errors from
// ConfirmSignUp are translated to wire form by mapCognitoError in
// handler.go.
package confirmsignup
