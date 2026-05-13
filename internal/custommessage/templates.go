package custommessage

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
)

//go:embed templates/*.html
var templatesFS embed.FS

// missingkey=error makes ExecuteTemplate fail loudly when the data struct
// is missing a field referenced in the template, instead of silently
// rendering "<no value>" into the email.
var emailTemplate = template.Must(
	template.New("email.html").
		Option("missingkey=error").
		ParseFS(templatesFS, "templates/email.html"),
)

type emailData struct {
	Subject       string
	Headline      string
	Subtitle      string
	Footer        string
	CodeParameter string
}

func renderEmail(data emailData) (string, error) {
	var buf bytes.Buffer
	if err := emailTemplate.ExecuteTemplate(&buf, "email.html", data); err != nil {
		return "", fmt.Errorf("render email template: %w", err)
	}
	return buf.String(), nil
}
