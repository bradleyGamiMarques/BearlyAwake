package auth

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
)

func handleSignUp(ctx context.Context, deps Deps, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body SignUpRequest
	if err := parseBody(req, &body); err != nil {
		return jsonError("INVALID_BODY", "Could not parse request body.", 400), nil
	}
	if body.Email == "" {
		return jsonError("MISSING_EMAIL", "Email is required.", 400), nil
	}
	if !isValidEmail(body.Email) {
		return jsonError("INVALID_EMAIL", "Enter a valid email address.", 400), nil
	}
	if body.Password == "" {
		return jsonError("MISSING_PASSWORD", "Password is required.", 400), nil
	}

	out, err := deps.Cognito.SignUp(ctx, &cognitoidentityprovider.SignUpInput{
		ClientId:   aws.String(deps.ClientID),
		SecretHash: deps.secretHash(body.Email),
		Username:   aws.String(body.Email),
		Password:   aws.String(body.Password),
		UserAttributes: []types.AttributeType{
			{Name: aws.String("email"), Value: aws.String(body.Email)},
		},
	})
	if err != nil {
		return events.APIGatewayProxyResponse{}, err
	}

	return jsonResponse(200, SignUpResponse{
		UserSub:             out.UserSub,
		UserConfirmed:       out.UserConfirmed,
		CodeDeliveryDetails: out.CodeDeliveryDetails,
	}), nil
}

func handleConfirmSignUp(ctx context.Context, deps Deps, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body ConfirmSignUpRequest
	if err := parseBody(req, &body); err != nil {
		return jsonError("INVALID_BODY", "Could not parse request body.", 400), nil
	}
	if body.Email == "" {
		return jsonError("MISSING_EMAIL", "Email is required.", 400), nil
	}
	if !isValidEmail(body.Email) {
		return jsonError("INVALID_EMAIL", "Enter a valid email address.", 400), nil
	}
	if body.Code == "" {
		return jsonError("MISSING_CODE", "Confirmation code is required.", 400), nil
	}

	_, err := deps.Cognito.ConfirmSignUp(ctx, &cognitoidentityprovider.ConfirmSignUpInput{
		ClientId:         aws.String(deps.ClientID),
		SecretHash:       deps.secretHash(body.Email),
		Username:         aws.String(body.Email),
		ConfirmationCode: aws.String(body.Code),
	})
	if err != nil {
		return events.APIGatewayProxyResponse{}, err
	}
	return jsonResponse(200, struct{}{}), nil
}

func handleResendConfirmation(ctx context.Context, deps Deps, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body ResendConfirmationRequest
	if err := parseBody(req, &body); err != nil {
		return jsonError("INVALID_BODY", "Could not parse request body.", 400), nil
	}
	if body.Email == "" {
		return jsonError("MISSING_FIELDS", "Email is required.", 400), nil
	}
	if !isValidEmail(body.Email) {
		return jsonError("INVALID_EMAIL", "Enter a valid email address.", 400), nil
	}

	out, err := deps.Cognito.ResendConfirmationCode(ctx, &cognitoidentityprovider.ResendConfirmationCodeInput{
		ClientId:   aws.String(deps.ClientID),
		SecretHash: deps.secretHash(body.Email),
		Username:   aws.String(body.Email),
	})
	if err != nil {
		return events.APIGatewayProxyResponse{}, err
	}

	return jsonResponse(200, ResendConfirmationResponse{
		CodeDeliveryDetails: out.CodeDeliveryDetails,
	}), nil
}

func handleSignIn(ctx context.Context, deps Deps, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body SignInRequest
	if err := parseBody(req, &body); err != nil {
		return jsonError("INVALID_BODY", "Could not parse request body.", 400), nil
	}
	if body.Email == "" {
		return jsonError("MISSING_EMAIL", "Email is required.", 400), nil
	}
	if !isValidEmail(body.Email) {
		return jsonError("INVALID_EMAIL", "Enter a valid email address.", 400), nil
	}
	if body.Password == "" {
		return jsonError("MISSING_PASSWORD", "Password is required.", 400), nil
	}

	authParams := map[string]string{
		"USERNAME": body.Email,
		"PASSWORD": body.Password,
	}
	deps.addSecretHash(authParams, body.Email)

	out, err := deps.Cognito.AdminInitiateAuth(ctx, &cognitoidentityprovider.AdminInitiateAuthInput{
		UserPoolId:     aws.String(deps.UserPoolID),
		ClientId:       aws.String(deps.ClientID),
		AuthFlow:       types.AuthFlowTypeAdminUserPasswordAuth,
		AuthParameters: authParams,
	})
	if err != nil {
		return events.APIGatewayProxyResponse{}, err
	}

	return jsonResponse(200, SignInResponse{
		AuthenticationResult: out.AuthenticationResult,
		ChallengeName:        out.ChallengeName,
		Session:              out.Session,
		ChallengeParameters:  out.ChallengeParameters,
	}), nil
}

func handleForgotPassword(ctx context.Context, deps Deps, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body ForgotPasswordRequest
	if err := parseBody(req, &body); err != nil {
		return jsonError("INVALID_BODY", "Could not parse request body.", 400), nil
	}
	if body.Email == "" {
		return jsonError("MISSING_FIELDS", "Email is required.", 400), nil
	}
	if !isValidEmail(body.Email) {
		return jsonError("INVALID_EMAIL", "Enter a valid email address.", 400), nil
	}

	out, err := deps.Cognito.ForgotPassword(ctx, &cognitoidentityprovider.ForgotPasswordInput{
		ClientId:   aws.String(deps.ClientID),
		SecretHash: deps.secretHash(body.Email),
		Username:   aws.String(body.Email),
	})
	if err != nil {
		return events.APIGatewayProxyResponse{}, err
	}

	return jsonResponse(200, ForgotPasswordResponse{
		CodeDeliveryDetails: out.CodeDeliveryDetails,
	}), nil
}

func handleResetPassword(ctx context.Context, deps Deps, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body ResetPasswordRequest
	if err := parseBody(req, &body); err != nil {
		return jsonError("INVALID_BODY", "Could not parse request body.", 400), nil
	}
	if body.Email == "" {
		return jsonError("MISSING_EMAIL", "Email is required.", 400), nil
	}
	if !isValidEmail(body.Email) {
		return jsonError("INVALID_EMAIL", "Enter a valid email address.", 400), nil
	}
	if body.Code == "" {
		return jsonError("MISSING_CODE", "Confirmation code is required.", 400), nil
	}
	if body.NewPassword == "" {
		return jsonError("MISSING_NEW_PASSWORD", "New password is required.", 400), nil
	}

	_, err := deps.Cognito.ConfirmForgotPassword(ctx, &cognitoidentityprovider.ConfirmForgotPasswordInput{
		ClientId:         aws.String(deps.ClientID),
		SecretHash:       deps.secretHash(body.Email),
		Username:         aws.String(body.Email),
		ConfirmationCode: aws.String(body.Code),
		Password:         aws.String(body.NewPassword),
	})
	if err != nil {
		return events.APIGatewayProxyResponse{}, err
	}
	return jsonResponse(200, struct{}{}), nil
}

func handleRefresh(ctx context.Context, deps Deps, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body RefreshRequest
	if err := parseBody(req, &body); err != nil {
		return jsonError("INVALID_BODY", "Could not parse request body.", 400), nil
	}
	if body.RefreshToken == "" {
		return jsonError("MISSING_REFRESH_TOKEN", "refresh_token is required.", 400), nil
	}
	if deps.ClientSecret != "" && body.Username == "" {
		// Confidential client refresh requires USERNAME alongside the
		// REFRESH_TOKEN so SECRET_HASH can be derived from the same
		// username Cognito issued the tokens to. The web's Server
		// Action reads cognito:username from the id-token cookie.
		return jsonError("MISSING_USERNAME", "username is required to refresh against a confidential client.", 400), nil
	}

	authParams := map[string]string{
		"REFRESH_TOKEN": body.RefreshToken,
	}
	if deps.ClientSecret != "" {
		authParams["USERNAME"] = body.Username
		deps.addSecretHash(authParams, body.Username)
	}

	out, err := deps.Cognito.AdminInitiateAuth(ctx, &cognitoidentityprovider.AdminInitiateAuthInput{
		UserPoolId:     aws.String(deps.UserPoolID),
		ClientId:       aws.String(deps.ClientID),
		AuthFlow:       types.AuthFlowTypeRefreshTokenAuth,
		AuthParameters: authParams,
	})
	if err != nil {
		return events.APIGatewayProxyResponse{}, err
	}
	if out.AuthenticationResult == nil {
		return jsonError("REFRESH_FAILED", "Could not refresh session.", 401), nil
	}

	return jsonResponse(200, RefreshResponse{
		AuthenticationResult: out.AuthenticationResult,
	}), nil
}

// Sign-out revokes the refresh token. Access and id tokens stay valid until
// their natural expiry (60 min) — the Server Action clears the cookies, so
// the client can't use them, and the refresh token is dead so no new pair
// can be minted. GlobalSignOut would also kill all other sessions across
// devices, which is heavier than this UI's "log out from this browser" intent.
func handleSignOut(ctx context.Context, deps Deps, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body SignOutRequest
	if err := parseBody(req, &body); err != nil {
		return jsonError("INVALID_BODY", "Could not parse request body.", 400), nil
	}
	if body.RefreshToken == "" {
		return jsonError("MISSING_FIELDS", "refresh_token is required.", 400), nil
	}

	revokeInput := &cognitoidentityprovider.RevokeTokenInput{
		ClientId: aws.String(deps.ClientID),
		Token:    aws.String(body.RefreshToken),
	}
	// RevokeToken on a confidential client requires the client to
	// authenticate via ClientSecret; on a public client the field must
	// stay nil. Mirrors the SECRET_HASH-vs-no-SECRET_HASH conditional
	// used by every other call here.
	if deps.ClientSecret != "" {
		revokeInput.ClientSecret = aws.String(deps.ClientSecret)
	}

	_, err := deps.Cognito.RevokeToken(ctx, revokeInput)
	if err != nil {
		return events.APIGatewayProxyResponse{}, err
	}
	return jsonResponse(200, struct{}{}), nil
}
