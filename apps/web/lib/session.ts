// Cookie-backed session for the Cognito tokens returned by the auth-api.
//
// Tokens go into three separate httpOnly+secure+sameSite=lax cookies. We
// don't add any application-level encryption on top — Cognito tokens are
// already JWS (RFC 7515 signed) and httpOnly cookies prevent JS access in
// the browser. jose is used only for decodeJwt to peek at the id_token's
// sub + email + cognito:username claims (no signature verification — we
// trust the cookie path since we just got these from Cognito ourselves
// seconds ago).
//
// Cookie names, options, and TTLs live in auth-cookies.ts so the
// Edge-runtime middleware can share them — see that file for why.

import { cookies } from 'next/headers';
import { decodeJwt } from 'jose';

import {
  AUTH_ACCESS_COOKIE,
  AUTH_ACCESS_TTL_SECONDS,
  AUTH_COOKIE_OPTS,
  AUTH_ID_COOKIE,
  AUTH_REFRESH_COOKIE,
  AUTH_REFRESH_TTL_MS,
} from './auth-cookies';

// Mirrors types.AuthenticationResultType from the Go auth-api response
// (PascalCase fields are the SDK shape coming through unmodified).
export interface AuthTokens {
  AccessToken: string;
  IdToken: string;
  RefreshToken: string;
  ExpiresIn?: number;
  TokenType?: string;
}

export interface Session {
  userId: string;
  // The immutable Cognito username (cognito:username claim). For our
  // email-as-username pool this equals userId today, but extracting it
  // explicitly keeps the refresh flow correct if the pool ever switches
  // to non-alias usernames — Cognito's REFRESH_TOKEN_AUTH requires
  // SECRET_HASH against this exact value.
  username: string;
  email: string;
  expiresAt: number;
}

export const createSession = async (tokens: AuthTokens): Promise<void> => {
  const store = await cookies();
  const ttlSeconds = tokens.ExpiresIn ?? AUTH_ACCESS_TTL_SECONDS;
  const accessExpiresAt = new Date(Date.now() + ttlSeconds * 1000);
  // auth_id and auth_refresh share an expiration that matches the
  // refresh token's lifetime. The id cookie's job is to carry the
  // cognito:username claim for the Edge proxy's proactive-refresh
  // path — without it, an idle user whose access token has lapsed
  // loses the username and gets bounced to /login even though
  // auth_refresh is still valid. The id token's own `exp` claim
  // (60 min, set by Cognito) still ages out cryptographically; the
  // cookie just persists long enough for the proxy to read the
  // claims and trigger a refresh.
  const longLivedExpiresAt = new Date(Date.now() + AUTH_REFRESH_TTL_MS);

  store.set(AUTH_ACCESS_COOKIE, tokens.AccessToken, {
    ...AUTH_COOKIE_OPTS,
    expires: accessExpiresAt,
  });
  store.set(AUTH_ID_COOKIE, tokens.IdToken, {
    ...AUTH_COOKIE_OPTS,
    expires: longLivedExpiresAt,
  });
  store.set(AUTH_REFRESH_COOKIE, tokens.RefreshToken, {
    ...AUTH_COOKIE_OPTS,
    expires: longLivedExpiresAt,
  });
};

export const deleteSession = async (): Promise<void> => {
  const store = await cookies();
  store.delete(AUTH_ACCESS_COOKIE);
  store.delete(AUTH_ID_COOKIE);
  store.delete(AUTH_REFRESH_COOKIE);
};

export const readSession = async (): Promise<Session | null> => {
  const store = await cookies();
  const idToken = store.get(AUTH_ID_COOKIE)?.value;
  if (!idToken) return null;

  try {
    const claims = decodeJwt(idToken);
    const sub = typeof claims.sub === 'string' ? claims.sub : null;
    const username =
      typeof claims['cognito:username'] === 'string'
        ? claims['cognito:username']
        : null;
    const email = typeof claims.email === 'string' ? claims.email : null;
    const exp = typeof claims.exp === 'number' ? claims.exp : 0;

    if (!sub || !username || !email) return null;
    return { userId: sub, username, email, expiresAt: exp * 1000 };
  } catch {
    return null;
  }
};

export const getRefreshToken = async (): Promise<string | null> => {
  const store = await cookies();
  return store.get(AUTH_REFRESH_COOKIE)?.value ?? null;
};
