package confirmsignup

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/cognitosecret"
	confirmsignuptypes "github.com/bradleyGamiMarques/BearlyAwake/internal/confirmsignup/types"
)

// ConfirmSignUp confirms a Cognito user with the code Cognito mailed them
// at sign-up. The user moves from UNCONFIRMED to CONFIRMED in the user
// pool. If in.Session is set (the auth-chain handle from SignUp),
// Cognito returns its own Session in the response that the caller can
// hand to InitiateAuth(USER_AUTH) for password-less auto-sign-in.
// Validation is the caller's responsibility. Any error returned is from
// the Cognito SDK and should be run through mapCognitoError before being
// shown to a client.
func ConfirmSignUp(ctx context.Context, opts Options, in confirmsignuptypes.ConfirmSignUpInput) (confirmsignuptypes.ConfirmSignUpOutput, error) {
	out, err := opts.Cognito.ConfirmSignUp(ctx, &cognitoidentityprovider.ConfirmSignUpInput{
		ClientId:         aws.String(opts.ClientID),
		SecretHash:       opts.secretHash(aws.ToString(in.Email)),
		Username:         in.Email,
		ConfirmationCode: in.Code,
		Session:          in.Session,
	})
	if err != nil {
		return confirmsignuptypes.ConfirmSignUpOutput{}, err
	}
	return confirmsignuptypes.ConfirmSignUpOutput{Session: out.Session}, nil
}

// secretHash returns the SECRET_HASH pointer Cognito expects on every
// credentialed call.
func (o Options) secretHash(username string) *string {
	h := cognitosecret.Hash(username, o.ClientID, o.ClientSecret)
	return &h
}
