// Package autherr defines the wire-shaped error envelope shared by every
// auth Lambda — sign-up, sign-in, confirm-sign-up, resend-confirmation,
// forgot-password, reset-password, refresh, and sign-out.
//
// Every non-2xx response from these Lambdas has the same JSON shape:
//
//	{"error": {"code": "...", "message": "..."}}
//
// Sharing the envelope here keeps the shape in one place. Each per-route
// package still owns its own ErrorCode constants (typed as autherr.Code)
// because the set of codes a Lambda emits is operation-specific.
package autherr

// Code is the machine-readable code returned in the `error.code` field of
// every non-2xx response. Typed over string so the compiler catches a
// typoed constant before it ships. Per-route packages declare their own
// constants of this type (e.g. signup/types.ErrorCodeMissingEmail).
type Code string

// Error is the wire shape inside the `error` envelope. Status is the HTTP
// status code the handler should set on the response; it's excluded from
// the JSON body (clients read it from the HTTP response line) but kept on
// the struct so the error and its status travel as one value, mirroring
// how *http.Response bundles StatusCode alongside Body.
type Error struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
}

// ErrorResponse is the top-level JSON shape for any non-2xx response.
// Defining it as a named type (rather than constructing an anonymous map
// at the call site) keeps the envelope shape in one place and lets tests
// decode against the same type the handler emits.
type ErrorResponse struct {
	Error Error `json:"error"`
}
