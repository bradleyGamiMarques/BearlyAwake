// Email format check for the auth flow.
// The regex is the WHATWG HTML5 type="email" pattern — the same check
// browsers apply on form submit. Keeping it here means client-side
// validation (this module) and server-side validation (internal/auth/
// validation.go) agree on what counts as a valid address.

const AUTH_EMAIL_PATTERN =
  /^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$/;

export const isAuthEmailValid = (email: string): boolean => AUTH_EMAIL_PATTERN.test(email);
