package refresh

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

	refreshtypes "github.com/bradleyGamiMarques/BearlyAwake/internal/refresh/types"
)

// Refresh exchanges a refresh token for a fresh access/id token pair.
// SECRET_HASH is keyed off the supplied USERNAME, which must match the
// username Cognito originally issued the tokens to. Validation is the
// caller's responsibility. Any error returned is from the Cognito SDK
// and should be run through mapCognitoError before being shown to a
// client.
func Refresh(ctx context.Context, opts Options, in refreshtypes.RefreshInput) (refreshtypes.RefreshOutput, error) {
	username := aws.ToString(in.Username)

	authParams := map[string]string{
		"REFRESH_TOKEN": aws.ToString(in.RefreshToken),
		"USERNAME":      username,
	}
	opts.addSecretHash(authParams, username)

	out, err := opts.Cognito.InitiateAuth(ctx, &cognitoidentityprovider.InitiateAuthInput{
		ClientId:       aws.String(opts.ClientID),
		AuthFlow:       cognitoidptypes.AuthFlowTypeRefreshTokenAuth,
		AuthParameters: authParams,
	})
	if err != nil {
		return refreshtypes.RefreshOutput{}, err
	}

	return refreshtypes.RefreshOutput{
		AuthenticationResult: out.AuthenticationResult,
	}, nil
}
