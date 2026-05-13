package auth

import "regexp"

// emailPattern mirrors the WHATWG HTML5 type="email" regex — the same check
// browsers apply on form submit and that apps/web/lib/auth-email-policy.ts
// applies on the client. Keeping client and server on the same regex avoids
// the case where one says "valid" and the other says "invalid".
//
// The pattern is split across concatenated string literals because raw
// strings (`...`) can't contain backticks, and the WHATWG character class
// includes a literal backtick.
var emailPattern = regexp.MustCompile(
	`^[a-zA-Z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+` +
		`@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?` +
		`(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`,
)

// isValidEmail reports whether s is a syntactically valid email address.
// Belt-and-suspenders: API Gateway's request validator already enforces
// format = "email" on every route that takes an email, but per-handler
// checks let us return a specific INVALID_EMAIL code if that validation
// is ever loosened or bypassed.
func isValidEmail(s string) bool {
	return emailPattern.MatchString(s)
}
