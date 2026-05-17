package resetpassword

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"

	resetpasswordtypes "github.com/bradleyGamiMarques/BearlyAwake/internal/resetpassword/types"
)

// ResetPassword completes the forgot-password flow: the caller delivers
// the code Cognito sent during /auth/forgot-password along with the new
// password, and Cognito sets the new password on the account. The user
// is NOT signed in by this call — the client routes them to /sign-in
// (or invokes auto-sign-in separately) once this succeeds. Validation
// is the caller's responsibility. Any error returned is from the
// Cognito SDK and should be run through mapCognitoError before being
// shown to a client.
func ResetPassword(ctx context.Context, opts Options, in resetpasswordtypes.ResetPasswordInput) (resetpasswordtypes.ResetPasswordOutput, error) {
	_, err := opts.Cognito.ConfirmForgotPassword(ctx, &cognitoidentityprovider.ConfirmForgotPasswordInput{
		ClientId:         aws.String(opts.ClientID),
		SecretHash:       opts.secretHash(aws.ToString(in.Email)),
		Username:         in.Email,
		ConfirmationCode: in.Code,
		Password:         in.NewPassword,
	})
	if err != nil {
		return resetpasswordtypes.ResetPasswordOutput{}, err
	}
	return resetpasswordtypes.ResetPasswordOutput{}, nil
}
