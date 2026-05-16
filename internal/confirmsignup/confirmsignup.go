package confirmsignup

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/cognitosecret"
	confirmsignuptypes "github.com/bradleyGamiMarques/BearlyAwake/internal/confirmsignup/types"
)

// ConfirmSignUp confirms a Cognito user with the code Cognito mailed them
// at sign-up. Returns an empty output on success; the meaningful side
// effect is the user moving from UNCONFIRMED to CONFIRMED in the user
// pool. Validation is the caller's responsibility. Any error returned is
// from the Cognito SDK and should be run through mapCognitoError before
// being shown to a client.
func ConfirmSignUp(ctx context.Context, opts Options, in confirmsignuptypes.ConfirmSignUpInput) (confirmsignuptypes.ConfirmSignUpOutput, error) {
	_, err := opts.Cognito.ConfirmSignUp(ctx, &cognitoidentityprovider.ConfirmSignUpInput{
		ClientId:         aws.String(opts.ClientID),
		SecretHash:       opts.secretHash(aws.ToString(in.Email)),
		Username:         in.Email,
		ConfirmationCode: in.Code,
	})
	if err != nil {
		return confirmsignuptypes.ConfirmSignUpOutput{}, err
	}
	return confirmsignuptypes.ConfirmSignUpOutput{}, nil
}

// secretHash returns the SECRET_HASH pointer Cognito expects on every
// credentialed call, or nil when no client secret is loaded. The nil
// result is load-bearing: a public client must omit the field entirely.
func (o Options) secretHash(username string) *string {
	if o.ClientSecret == "" {
		return nil
	}
	h := cognitosecret.Hash(username, o.ClientID, o.ClientSecret)
	return &h
}
