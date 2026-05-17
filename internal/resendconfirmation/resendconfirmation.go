package resendconfirmation

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/cognitosecret"
	resendconfirmationtypes "github.com/bradleyGamiMarques/BearlyAwake/internal/resendconfirmation/types"
)

// ResendConfirmationCode asks Cognito to re-deliver the verification
// code for an UNCONFIRMED user identified by in.Email. The user's state
// is unchanged — they remain UNCONFIRMED until ConfirmSignUp succeeds
// with the new code. Validation is the caller's responsibility. Any
// error returned is from the Cognito SDK and should be run through
// mapCognitoError before being shown to a client.
func ResendConfirmationCode(ctx context.Context, opts Options, in resendconfirmationtypes.ResendConfirmationCodeInput) (resendconfirmationtypes.ResendConfirmationCodeOutput, error) {
	out, err := opts.Cognito.ResendConfirmationCode(ctx, &cognitoidentityprovider.ResendConfirmationCodeInput{
		ClientId:   aws.String(opts.ClientID),
		SecretHash: opts.secretHash(aws.ToString(in.Email)),
		Username:   in.Email,
	})
	if err != nil {
		return resendconfirmationtypes.ResendConfirmationCodeOutput{}, err
	}
	return resendconfirmationtypes.ResendConfirmationCodeOutput{CodeDeliveryDetails: out.CodeDeliveryDetails}, nil
}

// secretHash returns the SECRET_HASH pointer Cognito expects on every
// credentialed call.
func (o Options) secretHash(username string) *string {
	h := cognitosecret.Hash(username, o.ClientID, o.ClientSecret)
	return &h
}
