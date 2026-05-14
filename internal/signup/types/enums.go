package types

import "github.com/bradleyGamiMarques/BearlyAwake/internal/autherr"

// Error codes the sign-up Lambda can emit. Typed as autherr.Code so the
// compiler catches a typoed constant and so they can be assigned directly
// to autherr.Error.Code without conversion.
const (
	ErrorCodeInvalidBody      autherr.Code = "INVALID_BODY"
	ErrorCodeMissingEmail     autherr.Code = "MISSING_EMAIL"
	ErrorCodeInvalidEmail     autherr.Code = "INVALID_EMAIL"
	ErrorCodeMissingPassword  autherr.Code = "MISSING_PASSWORD"
	ErrorCodeUsernameExists   autherr.Code = "USERNAME_EXISTS"
	ErrorCodeInvalidPassword  autherr.Code = "INVALID_PASSWORD"
	ErrorCodeInvalidParameter autherr.Code = "INVALID_PARAMETER"
	ErrorCodeRateLimited      autherr.Code = "RATE_LIMITED"
	ErrorCodeTimeout          autherr.Code = "TIMEOUT"
	ErrorCodeInternalError    autherr.Code = "INTERNAL_ERROR"
)
