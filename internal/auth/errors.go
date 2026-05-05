package auth

import (
	"errors"

	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
)

type apiError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// mapCognitoError translates an SDK error into a user-facing apiError.
// Returns the zero value when err is nil.
func mapCognitoError(err error) apiError {
	if err == nil {
		return apiError{}
	}

	var (
		usernameExists   *types.UsernameExistsException
		invalidPassword  *types.InvalidPasswordException
		codeMismatch     *types.CodeMismatchException
		expiredCode      *types.ExpiredCodeException
		notAuthorized    *types.NotAuthorizedException
		userNotConfirmed *types.UserNotConfirmedException
		userNotFound     *types.UserNotFoundException
		limitExceeded    *types.LimitExceededException
		tooManyRequests  *types.TooManyRequestsException
		invalidParam     *types.InvalidParameterException
	)

	switch {
	case errors.As(err, &usernameExists):
		return apiError{409, "USERNAME_EXISTS", "An account with this email already exists."}
	case errors.As(err, &invalidPassword):
		return apiError{400, "INVALID_PASSWORD", "Password doesn't meet the requirements."}
	case errors.As(err, &codeMismatch):
		return apiError{400, "CODE_MISMATCH", "That code isn't right. Try again."}
	case errors.As(err, &expiredCode):
		return apiError{400, "CODE_EXPIRED", "That code has expired. Request a new one."}
	// Cognito's prevent_user_existence_errors=ENABLED already collapses
	// "user not found" into NotAuthorized, but we map both to the same
	// surface error in case the setting is ever changed.
	case errors.As(err, &notAuthorized), errors.As(err, &userNotFound):
		return apiError{401, "INVALID_CREDENTIALS", "Incorrect email or password."}
	case errors.As(err, &userNotConfirmed):
		return apiError{403, "USER_NOT_CONFIRMED", "Please confirm your email first."}
	case errors.As(err, &limitExceeded), errors.As(err, &tooManyRequests):
		return apiError{429, "RATE_LIMITED", "Too many attempts. Wait a moment and try again."}
	case errors.As(err, &invalidParam):
		return apiError{400, "INVALID_PARAMETER", "One or more values are invalid."}
	}

	return apiError{500, "INTERNAL_ERROR", "Something went wrong. Please try again."}
}
