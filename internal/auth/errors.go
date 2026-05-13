package auth

import (
	"errors"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
)

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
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
		return apiError{Code: "USERNAME_EXISTS", Message: "An account with this email already exists.", Status: 409}
	case errors.As(err, &invalidPassword):
		return apiError{Code: "INVALID_PASSWORD", Message: "Password doesn't meet the requirements.", Status: 400}
	case errors.As(err, &codeMismatch):
		return apiError{Code: "CODE_MISMATCH", Message: "That code isn't right. Try again.", Status: 400}
	case errors.As(err, &expiredCode):
		return apiError{Code: "CODE_EXPIRED", Message: "That code has expired. Request a new one.", Status: 400}
	// Cognito's prevent_user_existence_errors=ENABLED already collapses
	// "user not found" into NotAuthorized, but we map both to the same
	// surface error in case the setting is ever changed.
	case errors.As(err, &notAuthorized), errors.As(err, &userNotFound):
		return apiError{Code: "INVALID_CREDENTIALS", Message: "Incorrect email or password.", Status: 401}
	case errors.As(err, &userNotConfirmed):
		return apiError{Code: "USER_NOT_CONFIRMED", Message: "Please confirm your email first.", Status: 403}
	case errors.As(err, &limitExceeded), errors.As(err, &tooManyRequests):
		return apiError{Code: "RATE_LIMITED", Message: "Too many attempts. Wait a moment and try again.", Status: 429}
	case errors.As(err, &invalidParam):
		// Cognito returns InvalidParameterException (not InvalidPasswordException)
		// for some password-policy violations like "password too short". The raw
		// message is already user-facing — surface it under INVALID_PASSWORD so
		// the UI can route it to the password field. Strip the policy prefix so
		// the user sees just "Password not long enough" instead of the noisy
		// "Password did not conform with policy: Password not long enough".
		var msg string
		if invalidParam.Message != nil {
			msg = *invalidParam.Message
		}
		if strings.Contains(msg, "Password") {
			clean := strings.TrimPrefix(msg, "Password did not conform with policy: ")
			return apiError{Code: "INVALID_PASSWORD", Message: clean, Status: 400}
		}
		return apiError{Code: "INVALID_PARAMETER", Message: "One or more values are invalid.", Status: 400}
	}

	return apiError{Code: "INTERNAL_ERROR", Message: "Something went wrong. Please try again.", Status: 500}
}
