package types

import "github.com/bradleyGamiMarques/BearlyAwake/internal/autherr"

// Error codes the resend-confirmation Lambda can emit. Typed as
// autherr.Code so the compiler catches a typoed constant and so they
// can be assigned directly to autherr.Error.Code without conversion.
const (
	ErrorCodeInvalidBody         autherr.Code = "INVALID_BODY"
	ErrorCodeMissingEmail        autherr.Code = "MISSING_EMAIL"
	ErrorCodeInvalidEmail        autherr.Code = "INVALID_EMAIL"
	ErrorCodeAlreadyConfirmed    autherr.Code = "ALREADY_CONFIRMED"
	ErrorCodeCodeDeliveryFailure autherr.Code = "CODE_DELIVERY_FAILURE"
	ErrorCodeInvalidParameter    autherr.Code = "INVALID_PARAMETER"
	ErrorCodeRateLimited         autherr.Code = "RATE_LIMITED"
	ErrorCodeTimeout             autherr.Code = "TIMEOUT"
	ErrorCodeInternalError       autherr.Code = "INTERNAL_ERROR"
)
