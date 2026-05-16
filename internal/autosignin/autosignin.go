package autosignin

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

	autosignintypes "github.com/bradleyGamiMarques/BearlyAwake/internal/autosignin/types"
)

// AutoSignIn finishes the post-sign-up flow: the caller has already
// completed SignUp + ConfirmSignUp, and now passes the Session returned
// by ConfirmSignUp. Cognito's USER_AUTH flow with a post-confirm Session
// accepts the just-verified OTP as the primary auth factor and returns
// AuthenticationResult tokens directly — no password needed.
//
// Validation is the caller's responsibility. Any error returned is from
// the Cognito SDK and should be run through mapCognitoError before being
// shown to a client.
func AutoSignIn(ctx context.Context, opts Options, in autosignintypes.AutoSignInInput) (autosignintypes.AutoSignInOutput, error) {
	authParams := map[string]string{
		"USERNAME": aws.ToString(in.Email),
	}
	opts.addSecretHash(authParams, aws.ToString(in.Email))

	out, err := opts.Cognito.AdminInitiateAuth(ctx, &cognitoidentityprovider.AdminInitiateAuthInput{
		UserPoolId:     aws.String(opts.UserPoolID),
		ClientId:       aws.String(opts.ClientID),
		AuthFlow:       cognitoidptypes.AuthFlowTypeUserAuth,
		AuthParameters: authParams,
		Session:        in.Session,
	})
	if err != nil {
		return autosignintypes.AutoSignInOutput{}, err
	}

	return autosignintypes.AutoSignInOutput{
		ChallengeName:        out.ChallengeName,
		AuthenticationResult: out.AuthenticationResult,
		Session:              out.Session,
		ChallengeParameters:  out.ChallengeParameters,
	}, nil
}
