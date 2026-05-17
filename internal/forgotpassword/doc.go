// Package forgotpassword implements the forgot-password Lambda's HTTP
// handler. It maps a single API Gateway route —
// POST /v1/auth/forgot-password — to AWS Cognito's ForgotPassword API.
//
// # Architecture: one Lambda per route
//
// This package is one of several being carved out of the auth-api
// monolith in internal/auth. Each route is becoming its own Lambda so we
// can scope IAM permissions per operation (this Lambda's role grants only
// cognito-idp:ForgotPassword), and so cold-start cost scales with the
// just-invoked route rather than the union of every auth call.
//
// Layout mirrors aws-sdk-go-v2's per-service convention:
//
//   - forgotpassword.ForgotPassword is the operation (analogous to
//     *Client.ForgotPassword).
//   - Options + LoadOptions construct cold-start state (analogous to the
//     SDK's Options struct).
//   - Handler + NewHandler wrap the operation in the Lambda runtime.
//   - forgotpassword/types is the wire-shape sub-package
//     (ForgotPasswordInput, ForgotPasswordOutput, ErrorCode).
//
// Validation runs before ForgotPassword is called; errors from
// ForgotPassword are translated to wire form by mapCognitoError in
// handler.go.
package forgotpassword
