// Pure decision logic for the proxy's auth-related branching. Both
// decideRefresh (should we swap the refresh token for a fresh access
// pair?) and hasValidSession (does this request already carry a usable
// session?) live here so the proxy stays tiny — cookie I/O + fetch
// only — and the policy stays testable in isolation. Vitest exercises
// the branches in auth-refresh.test.ts.

import { decodeJwt } from 'jose';

import { AUTH_REFRESH_WINDOW_MS } from './auth-cookies';

export type AuthRefreshDecision =
  | { action: 'noop' }
  | { action: 'refresh'; refreshToken: string; username: string };

// decideRefresh inspects the current cookies and returns what the
// middleware should do next. Anything that prevents a clean refresh
// (missing cookies, malformed id token, missing cognito:username,
// access token still far from expiry) returns 'noop' — the request
// proceeds with current cookies and the user notices nothing.
//
// 'refresh' carries the exact inputs the auth-api expects:
// refresh_token (verbatim from the cookie) and username (the
// cognito:username claim, since Cognito's REFRESH_TOKEN_AUTH derives
// SECRET_HASH against the immutable username, not the email alias).
//
// `now` is injected (rather than reading Date.now() inside) so tests
// can pin the clock; in production the middleware passes Date.now().
export const decideRefresh = (
  idToken: string | undefined,
  refreshToken: string | undefined,
  now: number,
): AuthRefreshDecision => {
  if (!idToken || !refreshToken) return { action: 'noop' };

  let claims;
  try {
    claims = decodeJwt(idToken);
  } catch {
    return { action: 'noop' };
  }

  const username =
    typeof claims['cognito:username'] === 'string'
      ? claims['cognito:username']
      : null;
  if (!username) return { action: 'noop' };

  const exp = typeof claims.exp === 'number' ? claims.exp : 0;
  if (!exp) return { action: 'noop' };

  const expMs = exp * 1000;
  // Refresh when within AUTH_REFRESH_WINDOW_MS of expiry, including
  // tokens that have already expired. An expired access token paired
  // with a still-valid refresh token is the most common case here —
  // user came back after the access window closed but well before the
  // 30-day refresh deadline.
  if (expMs - now > AUTH_REFRESH_WINDOW_MS) return { action: 'noop' };

  return { action: 'refresh', refreshToken, username };
};

// hasValidSession reports whether the id token cookie carries a still-
// valid (un-expired) session. The proxy uses this to bounce an authed
// user away from /login — /login is statically rendered, so the check
// can't live in the page itself. Mirrors the "usable session" notion
// in lib/session.ts but stays on the Edge runtime (no next/headers).
//
// Signature verification is intentionally skipped: the token came from
// our httpOnly cookie, which we set ourselves seconds-to-hours ago via
// a TLS-protected response from the auth-api. The `exp` claim is the
// thing we actually need to trust here, and Cognito's signature on the
// surrounding JWS is what made the cookie value trustworthy in the
// first place.
export const hasValidSession = (
  idToken: string | undefined,
  now: number,
): boolean => {
  if (!idToken) return false;
  try {
    const claims = decodeJwt(idToken);
    const exp = typeof claims.exp === 'number' ? claims.exp : 0;
    return exp > 0 && exp * 1000 > now;
  } catch {
    return false;
  }
};
