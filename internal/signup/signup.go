package signup

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/cognitosecret"
	signuptypes "github.com/bradleyGamiMarques/BearlyAwake/internal/signup/types"
)

// SignUp creates a new Cognito user from in. Returns the user sub,
// confirmation status, and code-delivery details. Validation is the
// caller's responsibility. Any error returned is from the Cognito SDK and
// should be run through mapCognitoError before being shown to a client.
func SignUp(ctx context.Context, opts Options, in signuptypes.SignUpInput) (signuptypes.SignUpOutput, error) {
	out, err := opts.Cognito.SignUp(ctx, &cognitoidentityprovider.SignUpInput{
		ClientId:   aws.String(opts.ClientID),
		SecretHash: opts.secretHash(aws.ToString(in.Email)),
		Username:   in.Email,
		Password:   in.Password,
		UserAttributes: []cognitoidptypes.AttributeType{
			{Name: aws.String("email"), Value: in.Email},
		},
	})
	if err != nil {
		return signuptypes.SignUpOutput{}, err
	}

	return signuptypes.SignUpOutput{
		UserSub:             out.UserSub,
		CodeDeliveryDetails: out.CodeDeliveryDetails,
		UserConfirmed:       out.UserConfirmed,
	}, nil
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
