package forgotpassword

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"

	forgotpasswordtypes "github.com/bradleyGamiMarques/BearlyAwake/internal/forgotpassword/types"
)

// ForgotPassword asks Cognito to send a password-reset code to the
// account identified by in.Email. The account state is unchanged — the
// user keeps their current password until ConfirmForgotPassword (the
// reset-password route) succeeds with the delivered code. Validation
// is the caller's responsibility. Any error returned is from the
// Cognito SDK and should be run through mapCognitoError before being
// shown to a client.
func ForgotPassword(ctx context.Context, opts Options, in forgotpasswordtypes.ForgotPasswordInput) (forgotpasswordtypes.ForgotPasswordOutput, error) {
	out, err := opts.Cognito.ForgotPassword(ctx, &cognitoidentityprovider.ForgotPasswordInput{
		ClientId:   aws.String(opts.ClientID),
		SecretHash: opts.secretHash(aws.ToString(in.Email)),
		Username:   in.Email,
	})
	if err != nil {
		return forgotpasswordtypes.ForgotPasswordOutput{}, err
	}
	return forgotpasswordtypes.ForgotPasswordOutput{CodeDeliveryDetails: out.CodeDeliveryDetails}, nil
}
