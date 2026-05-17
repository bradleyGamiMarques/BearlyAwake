// Package resendconfirmation implements the resend-confirmation
// Lambda's HTTP handler. It maps a single API Gateway route —
// POST /v1/auth/resend-confirmation — to AWS Cognito's
// ResendConfirmationCode API.
//
// # Architecture: one Lambda per route
//
// This package is one of several being carved out of the auth-api
// monolith in internal/auth. Each route is becoming its own Lambda so we
// can scope IAM permissions per operation (this Lambda's role grants only
// cognito-idp:ResendConfirmationCode), and so cold-start cost scales with
// the just-invoked route rather than the union of every auth call.
//
// Layout mirrors aws-sdk-go-v2's per-service convention:
//
//   - resendconfirmation.ResendConfirmation is the operation (analogous
//     to *Client.ResendConfirmationCode).
//   - Options + LoadOptions construct cold-start state (analogous to the
//     SDK's Options struct).
//   - Handler + NewHandler wrap the operation in the Lambda runtime.
//   - resendconfirmation/types is the wire-shape sub-package
//     (ResendConfirmationInput, ResendConfirmationOutput, Error,
//     ErrorCode).
//
// Validation runs before ResendConfirmation is called; errors from
// ResendConfirmation are translated to wire form by mapCognitoError in
// handler.go.
package resendconfirmation
