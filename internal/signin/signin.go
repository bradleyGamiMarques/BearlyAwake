package signin

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

	signintypes "github.com/bradleyGamiMarques/BearlyAwake/internal/signin/types"
)

// SignIn authenticates a user with email + password against Cognito's
// USER_PASSWORD_AUTH flow on the non-admin InitiateAuth API. The
// confidential app client requires SECRET_HASH alongside USERNAME and
// PASSWORD inside AuthParameters. Validation is the caller's
// responsibility. Any error returned is from the Cognito SDK and should
// be run through mapCognitoError before being shown to a client.
func SignIn(ctx context.Context, opts Options, in signintypes.SignInInput) (signintypes.SignInOutput, error) {
	username := aws.ToString(in.Email)

	authParams := map[string]string{
		"USERNAME": username,
		"PASSWORD": aws.ToString(in.Password),
	}
	opts.addSecretHash(authParams, username)

	out, err := opts.Cognito.InitiateAuth(ctx, &cognitoidentityprovider.InitiateAuthInput{
		ClientId:       aws.String(opts.ClientID),
		AuthFlow:       cognitoidptypes.AuthFlowTypeUserPasswordAuth,
		AuthParameters: authParams,
	})
	if err != nil {
		return signintypes.SignInOutput{}, err
	}

	return signintypes.SignInOutput{
		AuthenticationResult: out.AuthenticationResult,
		Session:              out.Session,
		ChallengeParameters:  out.ChallengeParameters,
		ChallengeName:        out.ChallengeName,
	}, nil
}
