package signout

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"

	signouttypes "github.com/bradleyGamiMarques/BearlyAwake/internal/signout/types"
)

// SignOut revokes the supplied refresh token. Access and id tokens
// stay valid until their natural expiry — the client clears its
// cookies and can't mint new ones without the revoked refresh token.
// ClientSecret is carried as a direct field on RevokeTokenInput rather
// than as SECRET_HASH because RevokeToken is the one credentialed
// Cognito API that accepts the secret in cleartext on a confidential
// client. Validation is the caller's responsibility. Any error
// returned is from the Cognito SDK and should be run through
// mapCognitoError before being shown to a client.
func SignOut(ctx context.Context, opts Options, in signouttypes.SignOutInput) (signouttypes.SignOutOutput, error) {
	_, err := opts.Cognito.RevokeToken(ctx, &cognitoidentityprovider.RevokeTokenInput{
		ClientId:     aws.String(opts.ClientID),
		ClientSecret: aws.String(opts.ClientSecret),
		Token:        in.RefreshToken,
	})
	if err != nil {
		return signouttypes.SignOutOutput{}, err
	}
	return signouttypes.SignOutOutput{}, nil
}
