// Package custommessage implements Cognito's Custom Message Lambda trigger.
// It renders branded HTML email content for sign-up, resend confirmation,
// forgot-password, and MFA challenge messages before Cognito sends them
// through SES.
package custommessage

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
)

const (
	triggerSignUp         = "CustomMessage_SignUp"
	triggerResendCode     = "CustomMessage_ResendCode"
	triggerForgotPassword = "CustomMessage_ForgotPassword"
	triggerAuthentication = "CustomMessage_Authentication"
)

type emailContent struct {
	Subject  string
	Headline string
	Subtitle string
	Footer   string
}

func contentFor(trigger string) (emailContent, bool) {
	switch trigger {
	case triggerSignUp, triggerResendCode:
		return emailContent{
			Subject:  "Confirm your BearlyAwake account",
			Headline: "Welcome to BearlyAwake",
			Subtitle: "Use the code below to confirm your email address.",
			Footer:   "If you didn't sign up for BearlyAwake, just ignore this email.",
		}, true
	case triggerForgotPassword:
		return emailContent{
			Subject:  "Reset your BearlyAwake password",
			Headline: "Reset your password",
			Subtitle: "Use the code below to choose a new password.",
			Footer:   "If this wasn't you, just ignore this email — your password won't change unless someone enters the code above.",
		}, true
	case triggerAuthentication:
		return emailContent{
			Subject:  "Sign in to BearlyAwake",
			Headline: "Sign in to BearlyAwake",
			Subtitle: "Use the code below to finish signing in.",
			Footer:   "If this wasn't you, we recommend taking steps to protect your account by changing your password.",
		}, true
	}
	return emailContent{}, false
}

func Handler(ctx context.Context, event events.CognitoEventUserPoolsCustomMessage) (events.CognitoEventUserPoolsCustomMessage, error) {
	content, ok := contentFor(event.TriggerSource)
	if !ok {
		return event, nil
	}

	body, err := renderEmail(emailData{
		Subject:       content.Subject,
		Headline:      content.Headline,
		Subtitle:      content.Subtitle,
		Footer:        content.Footer,
		CodeParameter: event.Request.CodeParameter,
	})
	if err != nil {
		return event, err
	}

	event.Response.EmailSubject = content.Subject
	event.Response.EmailMessage = body
	return event, nil
}
