package custommessage

import (
	"context"
	"strings"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

// newEvent builds a CognitoEventUserPoolsCustomMessage with the given
// trigger and code parameter, leaving the Response zero so tests can
// observe what the handler writes.
func newEvent(trigger, code string) events.CognitoEventUserPoolsCustomMessage {
	return events.CognitoEventUserPoolsCustomMessage{
		CognitoEventUserPoolsHeader: events.CognitoEventUserPoolsHeader{
			TriggerSource: trigger,
		},
		Request: events.CognitoEventUserPoolsCustomMessageRequest{
			CodeParameter: code,
		},
	}
}

// TestHandler_SignUpTrigger pins the user-facing copy for new-account
// confirmation emails: the SignUp trigger must produce the
// "Confirm your BearlyAwake account" subject and a body that actually
// embeds the Cognito {####} code parameter. If a refactor accidentally
// swaps subject lines between triggers or stops rendering the code,
// this test should catch it before users see a broken email.
func TestHandler_SignUpTrigger(t *testing.T) {
	const code = "123456"
	resp, err := Handler(context.Background(), newEvent(triggerSignUp, code))
	if err != nil {
		t.Fatalf("Handler returned error %v", err)
	}
	if got, want := resp.Response.EmailSubject, "Confirm your BearlyAwake account"; got != want {
		t.Errorf("EmailSubject = %q, want %q", got, want)
	}
	if got := resp.Response.EmailMessage; got == "" {
		t.Errorf("EmailMessage is empty, want non-empty")
	}
	if got := resp.Response.EmailMessage; !strings.Contains(got, code) {
		t.Errorf("EmailMessage does not contain code %q, body %s", code, got)
	}
}

// TestHandler_ResendCodeTrigger pins that the resend-confirmation
// trigger reuses the SignUp copy. The two triggers intentionally share
// content (a resend is still asking the user to confirm), so this test
// guards against someone splitting them without updating both branches.
func TestHandler_ResendCodeTrigger(t *testing.T) {
	const code = "234567"
	resp, err := Handler(context.Background(), newEvent(triggerResendCode, code))
	if err != nil {
		t.Fatalf("Handler returned error %v", err)
	}
	if got, want := resp.Response.EmailSubject, "Confirm your BearlyAwake account"; got != want {
		t.Errorf("EmailSubject = %q, want %q", got, want)
	}
	if got := resp.Response.EmailMessage; got == "" {
		t.Errorf("EmailMessage is empty, want non-empty")
	}
	if got := resp.Response.EmailMessage; !strings.Contains(got, code) {
		t.Errorf("EmailMessage does not contain code %q, body %s", code, got)
	}
}

// TestHandler_ForgotPasswordTrigger pins the password-reset copy.
// Distinct subject from the sign-up flow because the user's mental
// model is different ("reset" vs. "confirm"), and the wrong subject
// can make a legitimate reset email look like a phishing attempt.
func TestHandler_ForgotPasswordTrigger(t *testing.T) {
	const code = "345678"
	resp, err := Handler(context.Background(), newEvent(triggerForgotPassword, code))
	if err != nil {
		t.Fatalf("Handler returned error %v", err)
	}
	if got, want := resp.Response.EmailSubject, "Reset your BearlyAwake password"; got != want {
		t.Errorf("EmailSubject = %q, want %q", got, want)
	}
	if got := resp.Response.EmailMessage; got == "" {
		t.Errorf("EmailMessage is empty, want non-empty")
	}
	if got := resp.Response.EmailMessage; !strings.Contains(got, code) {
		t.Errorf("EmailMessage does not contain code %q, body %s", code, got)
	}
}

// TestHandler_AuthenticationTrigger pins the email-OTP sign-in copy
// (the Cognito "CustomMessage_Authentication" trigger fires for the
// email leg of USER_AUTH challenges). Wrong subject here breaks the
// sign-in funnel because users filter for "sign in" in their inbox.
func TestHandler_AuthenticationTrigger(t *testing.T) {
	const code = "456789"
	resp, err := Handler(context.Background(), newEvent(triggerAuthentication, code))
	if err != nil {
		t.Fatalf("Handler returned error %v", err)
	}
	if got, want := resp.Response.EmailSubject, "Sign in to BearlyAwake"; got != want {
		t.Errorf("EmailSubject = %q, want %q", got, want)
	}
	if got := resp.Response.EmailMessage; got == "" {
		t.Errorf("EmailMessage is empty, want non-empty")
	}
	if got := resp.Response.EmailMessage; !strings.Contains(got, code) {
		t.Errorf("EmailMessage does not contain code %q, body %s", code, got)
	}
}

// TestHandler_UnknownTrigger_PassesThrough pins the "do no harm" branch:
// Cognito can introduce new CustomMessage_* triggers (e.g. admin-create
// flows), and the handler must hand the event back untouched rather
// than wiping Response with empty strings, which would deliver a blank
// email through SES.
func TestHandler_UnknownTrigger_PassesThrough(t *testing.T) {
	const (
		sentinelSubject = "preexisting-subject"
		sentinelMessage = "preexisting-message"
		sentinelSMS     = "preexisting-sms"
	)
	event := events.CognitoEventUserPoolsCustomMessage{
		CognitoEventUserPoolsHeader: events.CognitoEventUserPoolsHeader{
			TriggerSource: "CustomMessage_SomethingNew",
		},
		Request: events.CognitoEventUserPoolsCustomMessageRequest{
			CodeParameter: "999999",
		},
		Response: events.CognitoEventUserPoolsCustomMessageResponse{
			EmailSubject: sentinelSubject,
			EmailMessage: sentinelMessage,
			SMSMessage:   sentinelSMS,
		},
	}

	resp, err := Handler(context.Background(), event)
	if err != nil {
		t.Fatalf("Handler returned error %v", err)
	}
	if got, want := resp.Response.EmailSubject, sentinelSubject; got != want {
		t.Errorf("EmailSubject = %q, want %q (unchanged)", got, want)
	}
	if got, want := resp.Response.EmailMessage, sentinelMessage; got != want {
		t.Errorf("EmailMessage = %q, want %q (unchanged)", got, want)
	}
	if got, want := resp.Response.SMSMessage, sentinelSMS; got != want {
		t.Errorf("SMSMessage = %q, want %q (unchanged)", got, want)
	}
}

// TestHandler_PreservesEventFields pins that the handler is a pure
// decorator on Response. Cognito relies on UserName, Region, UserPoolId,
// and CallerContext round-tripping verbatim; clobbering any of them
// makes the trigger response invalid and the email never sends.
func TestHandler_PreservesEventFields(t *testing.T) {
	event := events.CognitoEventUserPoolsCustomMessage{
		CognitoEventUserPoolsHeader: events.CognitoEventUserPoolsHeader{
			Version:       "1",
			TriggerSource: triggerSignUp,
			Region:        "us-east-1",
			UserPoolID:    "us-east-1_TESTPOOL",
			UserName:      "user@example.com",
			CallerContext: events.CognitoEventUserPoolsCallerContext{
				AWSSDKVersion: "aws-sdk-unknown-unknown",
				ClientID:      "5lb8cms2a7di4fntltest11111",
			},
		},
		Request: events.CognitoEventUserPoolsCustomMessageRequest{
			CodeParameter: "123456",
		},
	}

	resp, err := Handler(context.Background(), event)
	if err != nil {
		t.Fatalf("Handler returned error %v", err)
	}
	if got, want := resp.Version, event.Version; got != want {
		t.Errorf("Version = %q, want %q", got, want)
	}
	if got, want := resp.TriggerSource, event.TriggerSource; got != want {
		t.Errorf("TriggerSource = %q, want %q", got, want)
	}
	if got, want := resp.Region, event.Region; got != want {
		t.Errorf("Region = %q, want %q", got, want)
	}
	if got, want := resp.UserPoolID, event.UserPoolID; got != want {
		t.Errorf("UserPoolID = %q, want %q", got, want)
	}
	if got, want := resp.UserName, event.UserName; got != want {
		t.Errorf("UserName = %q, want %q", got, want)
	}
	if got, want := resp.CallerContext, event.CallerContext; got != want {
		t.Errorf("CallerContext = %+v, want %+v", got, want)
	}
}

// TestContentFor_KnownTriggers locks in the trigger→copy mapping in one
// place. A table here is cheaper to maintain than four near-identical
// Handler-level tests when copy changes, and it catches Subject/Headline
// drift (e.g. if a refactor accidentally points two triggers at the
// same emailContent struct).
func TestContentFor_KnownTriggers(t *testing.T) {
	cases := []struct {
		name        string
		trigger     string
		wantSubject string
		wantHead    string
	}{
		{
			name:        "sign up",
			trigger:     triggerSignUp,
			wantSubject: "Confirm your BearlyAwake account",
			wantHead:    "Welcome to BearlyAwake",
		},
		{
			name:        "resend code",
			trigger:     triggerResendCode,
			wantSubject: "Confirm your BearlyAwake account",
			wantHead:    "Welcome to BearlyAwake",
		},
		{
			name:        "forgot password",
			trigger:     triggerForgotPassword,
			wantSubject: "Reset your BearlyAwake password",
			wantHead:    "Reset your password",
		},
		{
			name:        "authentication",
			trigger:     triggerAuthentication,
			wantSubject: "Sign in to BearlyAwake",
			wantHead:    "Sign in to BearlyAwake",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			content, ok := contentFor(tc.trigger)
			if got, want := ok, true; got != want {
				t.Fatalf("contentFor(%q) ok = %t, want %t", tc.trigger, got, want)
			}
			if got, want := content.Subject, tc.wantSubject; got != want {
				t.Errorf("Subject = %q, want %q", got, want)
			}
			if got, want := content.Headline, tc.wantHead; got != want {
				t.Errorf("Headline = %q, want %q", got, want)
			}
		})
	}
}

// TestContentFor_UnknownTrigger pins the zero-value, ok=false contract
// that Handler relies on to decide whether to pass through. If
// contentFor ever starts returning a populated emailContent for an
// unknown trigger, Handler would render and send a misleading email.
func TestContentFor_UnknownTrigger(t *testing.T) {
	content, ok := contentFor("CustomMessage_DoesNotExist")
	if got, want := ok, false; got != want {
		t.Errorf("ok = %t, want %t", got, want)
	}
	if got, want := content, (emailContent{}); got != want {
		t.Errorf("content = %+v, want %+v", got, want)
	}
}

// TestRenderEmail_IncludesCode pins that the {{.CodeParameter}}
// placeholder in templates/email.html is actually wired to emailData.
// The whole point of the trigger is delivering that code, so a
// template typo (e.g. {{.Code}}) must fail loudly here rather than in
// production when users get a blank verification card.
func TestRenderEmail_IncludesCode(t *testing.T) {
	const code = "654321"
	out, err := renderEmail(emailData{
		Subject:       "subject",
		Headline:      "headline",
		Subtitle:      "subtitle",
		Footer:        "footer",
		CodeParameter: code,
	})
	if err != nil {
		t.Fatalf("renderEmail returned error %v", err)
	}
	if !strings.Contains(out, code) {
		t.Errorf("renderEmail output does not contain code %q, output %s", code, out)
	}
}

// TestRenderEmail_MissingFieldFails exercises the Option("missingkey=error")
// configuration on emailTemplate. renderEmail itself only accepts
// emailData, so the type system already guarantees every referenced
// field is present — we have to call emailTemplate.ExecuteTemplate
// directly with a map missing a referenced key to actually hit the
// missingkey path.
func TestRenderEmail_MissingFieldFails(t *testing.T) {
	var sink strings.Builder
	err := emailTemplate.ExecuteTemplate(&sink, "email.html", map[string]any{
		"Subject":  "subject",
		"Headline": "headline",
		"Subtitle": "subtitle",
		"Footer":   "footer",
		// CodeParameter intentionally omitted.
	})
	if err == nil {
		t.Fatalf("ExecuteTemplate err = nil, want non-nil for missing key")
	}
	if got, want := err.Error(), "map has no entry for key"; !strings.Contains(got, want) {
		t.Errorf("err = %q, want substring %q", got, want)
	}
}
