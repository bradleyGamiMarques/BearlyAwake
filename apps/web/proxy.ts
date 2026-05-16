// Edge-runtime handler for two intertwined auth concerns:
//
//   1. Proactive session refresh — runs on every matched request so
//      users don't get bounced to /login every 60 minutes despite
//      holding a valid 30-day refresh token in their auth_refresh
//      cookie.
//
//   2. /login redirect — an already-authed user hitting /login gets
//      sent to '/'. /login is statically rendered (see
//      app/login/page.tsx), so this can't live in the page itself.
//      The check happens after refresh resolution so a user with a
//      stale access but valid refresh is silently re-authed and
//      bounced, instead of being shown a sign-in form they don't
//      need.
//
// The decision logic (refresh-or-not, has-valid-session) lives in
// lib/auth-refresh.ts as pure functions so the policy is testable
// in isolation. This file does the I/O: read cookies, ask the
// auth-api to swap the refresh token for a fresh access+id pair,
// write the new cookies, and pick redirect-vs-passthrough.
//
// Cognito's REFRESH_TOKEN_AUTH does not rotate the refresh token, so
// we only update the two short-lived cookies. The 30-day
// auth_refresh cookie keeps its expiration.
//
// File convention note: as of Next.js 16 this lives in proxy.ts (the
// former middleware.ts convention is deprecated). The handler runs
// on the Edge runtime — no next/headers, no Node-only APIs;
// process.env and fetch are fine.

import { NextResponse, type NextRequest } from 'next/server';

import {
  AUTH_ACCESS_COOKIE,
  AUTH_ACCESS_TTL_SECONDS,
  AUTH_COOKIE_OPTS,
  AUTH_ID_COOKIE,
  AUTH_REFRESH_COOKIE,
  AUTH_REFRESH_TTL_MS,
} from './lib/auth-cookies';
import { decideRefresh, hasValidSession } from './lib/auth-refresh';
import { apiBaseUrl } from './lib/env';

interface RefreshResponseBody {
  authentication_result?: {
    AccessToken?: string;
    IdToken?: string;
    ExpiresIn?: number;
  };
}

export const proxy = async (request: NextRequest): Promise<NextResponse> => {
  const idToken = request.cookies.get(AUTH_ID_COOKIE)?.value;
  const refreshToken = request.cookies.get(AUTH_REFRESH_COOKIE)?.value;
  const isLoginPath = request.nextUrl.pathname === '/login';
  const now = Date.now();
  const redirectHome = (): NextResponse =>
    NextResponse.redirect(new URL('/', request.url));

  const decision = decideRefresh(idToken, refreshToken, now);
  if (decision.action === 'noop') {
    // No refresh needed. If the user is already authed and is on
    // /login, bounce them home; otherwise pass through.
    if (isLoginPath && hasValidSession(idToken, now)) {
      return redirectHome();
    }
    return NextResponse.next();
  }

  let res: Response;
  try {
    res = await fetch(`${apiBaseUrl}/auth/refresh`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        refresh_token: decision.refreshToken,
        username: decision.username,
      }),
      cache: 'no-store',
    });
  } catch (err) {
    // Network blip etc. Let the request through with current cookies;
    // the next request will try again. Infra errors don't leak to the
    // user (memory: feedback_infra_errors_dont_leak_to_users) — log
    // for developers via the Edge runtime's console.
    console.error('[proxy] refresh fetch failed', err);
    return NextResponse.next();
  }

  if (!res.ok) {
    // 401/403 means the refresh token itself is no longer valid
    // (revoked, expired, user deleted, app client rotated). Clear all
    // auth cookies so the next request sees a clean unauthenticated
    // state — Server Actions / pages will redirect to /login on their
    // own. This implements the "clear session on refresh failure"
    // follow-up tracked in project memory.
    if (res.status === 401 || res.status === 403) {
      const response = NextResponse.next();
      response.cookies.delete(AUTH_ACCESS_COOKIE);
      response.cookies.delete(AUTH_ID_COOKIE);
      response.cookies.delete(AUTH_REFRESH_COOKIE);
      return response;
    }
    // 5xx / 429 / anything else: transient. Let the request through
    // with current cookies and retry on the next matched request.
    console.error(`[proxy] refresh returned ${res.status}`);
    return NextResponse.next();
  }

  const data = (await res.json().catch(() => ({}))) as RefreshResponseBody;
  const tokens = data.authentication_result;

  if (!tokens?.AccessToken || !tokens?.IdToken) {
    console.error('[proxy] refresh response missing tokens');
    return NextResponse.next();
  }

  const ttlSeconds = tokens.ExpiresIn ?? AUTH_ACCESS_TTL_SECONDS;
  const accessExpiresAt = new Date(now + ttlSeconds * 1000);
  // auth_id outlives the access token so an idle user whose access
  // cookie has lapsed still has their cognito:username claim on the
  // next visit — without it, the proxy can't compute SECRET_HASH and
  // they bounce to /login despite a valid auth_refresh. Matches the
  // expiration createSession sets on first sign-in (see session.ts).
  const idExpiresAt = new Date(now + AUTH_REFRESH_TTL_MS);

  // Refresh succeeded, so the request is now authed. If they were
  // heading to /login, bounce them to '/' — and carry the fresh
  // cookies on the redirect response so the follow-up request to '/'
  // doesn't re-run the same refresh.
  const response = isLoginPath ? redirectHome() : NextResponse.next();
  response.cookies.set(AUTH_ACCESS_COOKIE, tokens.AccessToken, {
    ...AUTH_COOKIE_OPTS,
    expires: accessExpiresAt,
  });
  response.cookies.set(AUTH_ID_COOKIE, tokens.IdToken, {
    ...AUTH_COOKIE_OPTS,
    expires: idExpiresAt,
  });
  return response;
};

// Skip Next.js internal asset paths and the favicon — every other
// route gets refresh evaluation. decideRefresh returns 'noop' for
// requests without cookies (e.g. an anonymous visitor hitting the
// landing page), so unauthenticated traffic pays only the cost of
// a single cookie read.
export const config = {
  matcher: [
    '/((?!_next/static|_next/image|favicon.ico|sitemap.xml|robots.txt).*)',
  ],
};
