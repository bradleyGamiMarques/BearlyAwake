// Package resetpassword implements the reset-password Lambda's HTTP
// handler. It maps a single API Gateway route —
// POST /v1/auth/reset-password — to AWS Cognito's ConfirmForgotPassword
// API.
//
// # Architecture: one Lambda per route
//
// This package is one of several being carved out of the auth-api
// monolith in internal/auth. Each route is becoming its own Lambda so we
// can scope IAM permissions per operation (this Lambda's role grants only
// cognito-idp:ConfirmForgotPassword), and so cold-start cost scales with
// the just-invoked route rather than the union of every auth call.
//
// Layout mirrors aws-sdk-go-v2's per-service convention:
//
//   - resetpassword.ResetPassword is the operation (analogous to
//     *Client.ConfirmForgotPassword).
//   - Options + LoadOptions construct cold-start state (analogous to the
//     SDK's Options struct).
//   - Handler + NewHandler wrap the operation in the Lambda runtime.
//   - resetpassword/types is the wire-shape sub-package
//     (ResetPasswordInput, ResetPasswordOutput, ErrorCode).
//
// Validation runs before ResetPassword is called; errors from
// ResetPassword are translated to wire form by mapCognitoError in
// handler.go.
package resetpassword
