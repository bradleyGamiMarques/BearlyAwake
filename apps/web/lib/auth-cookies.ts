// Cookie names, options, and TTLs shared between the Server-Action
// session helpers (apps/web/lib/session.ts) and the Edge-runtime
// middleware (apps/web/middleware.ts).
//
// Middleware can't import session.ts because session.ts imports
// next/headers, which isn't available in the Edge runtime. Keeping
// these constants here gives both sides one source of truth — if the
// cookie names ever drift between writer and reader the session
// silently breaks, so this file is load-bearing.

export const AUTH_ACCESS_COOKIE = 'auth_access';
export const AUTH_ID_COOKIE = 'auth_id';
export const AUTH_REFRESH_COOKIE = 'auth_refresh';

// Short-lived bridge cookie set by signUpAction and consumed (then
// deleted) by confirmSignUpAction to chain post-sign-up auto-sign-in.
// httpOnly so the Cognito Session value never reaches client-side JS —
// the only paths that touch it are Server Actions running on the
// server. TTL matches Cognito's auth_session_validity (3 minutes per
// the user pool client in environments/sandbox/cognito.tf); after that
// the auto-sign-in chain expires and the user gets bounced to /sign-in
// with the account already confirmed.
export const AUTH_SIGNUP_SESSION_COOKIE = 'auth_signup_session';
export const AUTH_SIGNUP_SESSION_TTL_SECONDS = 3 * 60;

// Cognito's defaults per the app client config in
// environments/sandbox/cognito.tf: 60-minute access/id tokens,
// 30-day refresh tokens.
export const AUTH_ACCESS_TTL_SECONDS = 60 * 60;
export const AUTH_REFRESH_TTL_MS = 30 * 24 * 60 * 60 * 1000;

// How close to access-token expiry the middleware proactively
// refreshes. Picked larger than typical request latency so a page
// load on a token that's about to expire doesn't race the deadline
// — the refresh fires while the token is still valid for the
// downstream Server Actions running on the same request.
export const AUTH_REFRESH_WINDOW_MS = 5 * 60 * 1000;

export const AUTH_COOKIE_OPTS = {
  httpOnly: true,
  secure: true,
  sameSite: 'lax',
  path: '/',
} as const;
