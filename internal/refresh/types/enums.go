package types

import "github.com/bradleyGamiMarques/BearlyAwake/internal/autherr"

// Error codes the refresh Lambda can emit. Typed as autherr.Code so the
// compiler catches a typoed constant and so they can be assigned
// directly to autherr.Error.Code without conversion.
const (
	ErrorCodeInvalidBody         autherr.Code = "INVALID_BODY"
	ErrorCodeMissingRefreshToken autherr.Code = "MISSING_REFRESH_TOKEN"
	ErrorCodeMissingUsername     autherr.Code = "MISSING_USERNAME"
	ErrorCodeInvalidRefreshToken autherr.Code = "INVALID_REFRESH_TOKEN"
	ErrorCodeRefreshFailed       autherr.Code = "REFRESH_FAILED"
	ErrorCodeInvalidParameter    autherr.Code = "INVALID_PARAMETER"
	ErrorCodeRateLimited         autherr.Code = "RATE_LIMITED"
	ErrorCodeTimeout             autherr.Code = "TIMEOUT"
	ErrorCodeInternalError       autherr.Code = "INTERNAL_ERROR"
)
