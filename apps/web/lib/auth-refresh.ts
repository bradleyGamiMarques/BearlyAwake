// Pure decision logic for proactive token refresh. The middleware in
// apps/web/middleware.ts calls decideRefresh on every matched request
// to figure out whether the access token is close enough to expiry to
// warrant calling /auth/refresh — without doing any I/O itself.
//
// Extracting the decision as a pure function keeps the middleware tiny
// (cookie I/O + fetch) and the policy testable. Vitest exercises the
// branches in auth-refresh.test.ts.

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
