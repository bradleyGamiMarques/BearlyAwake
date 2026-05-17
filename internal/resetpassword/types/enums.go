package types

import "github.com/bradleyGamiMarques/BearlyAwake/internal/autherr"

// Error codes the reset-password Lambda can emit. Typed as autherr.Code
// so the compiler catches a typoed constant and so they can be assigned
// directly to autherr.Error.Code without conversion.
const (
	ErrorCodeInvalidBody        autherr.Code = "INVALID_BODY"
	ErrorCodeMissingEmail       autherr.Code = "MISSING_EMAIL"
	ErrorCodeInvalidEmail       autherr.Code = "INVALID_EMAIL"
	ErrorCodeMissingCode        autherr.Code = "MISSING_CODE"
	ErrorCodeMissingNewPassword autherr.Code = "MISSING_NEW_PASSWORD"
	ErrorCodeInvalidCode        autherr.Code = "INVALID_CODE"
	ErrorCodeExpiredCode        autherr.Code = "EXPIRED_CODE"
	ErrorCodeInvalidPassword    autherr.Code = "INVALID_PASSWORD"
	ErrorCodeInvalidParameter   autherr.Code = "INVALID_PARAMETER"
	ErrorCodeRateLimited        autherr.Code = "RATE_LIMITED"
	ErrorCodeTimeout            autherr.Code = "TIMEOUT"
	ErrorCodeInternalError      autherr.Code = "INTERNAL_ERROR"
)
