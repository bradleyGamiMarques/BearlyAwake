// Cookie-backed session for the Cognito tokens returned by the auth-api.
//
// Tokens go into three separate httpOnly+secure+sameSite=lax cookies. We
// don't add any application-level encryption on top — Cognito tokens are
// already JWS (RFC 7515 signed) and httpOnly cookies prevent JS access in
// the browser. jose is used only for decodeJwt to peek at the id_token's
// sub + email claims (no signature verification — we trust the cookie path
// since we just got these from Cognito ourselves seconds ago).

import { cookies } from 'next/headers';
import { decodeJwt } from 'jose';

const ACCESS_TOKEN_COOKIE = 'auth_access';
const ID_TOKEN_COOKIE = 'auth_id';
const REFRESH_TOKEN_COOKIE = 'auth_refresh';

// Cognito access/id tokens default to 60 min; refresh defaults to 30 days
// per the App Client config in environments/sandbox/cognito.tf.
const DEFAULT_ACCESS_TTL_SECONDS = 60 * 60;
const REFRESH_TTL_MS = 30 * 24 * 60 * 60 * 1000;

const COOKIE_OPTS = {
  httpOnly: true,
  secure: true,
  sameSite: 'lax' as const,
  path: '/',
};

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
  email: string;
  expiresAt: number;
}

export const createSession = async (tokens: AuthTokens): Promise<void> => {
  const store = await cookies();
  const ttlSeconds = tokens.ExpiresIn ?? DEFAULT_ACCESS_TTL_SECONDS;
  const accessExpiresAt = new Date(Date.now() + ttlSeconds * 1000);

  store.set(ACCESS_TOKEN_COOKIE, tokens.AccessToken, {
    ...COOKIE_OPTS,
    expires: accessExpiresAt,
  });
  store.set(ID_TOKEN_COOKIE, tokens.IdToken, {
    ...COOKIE_OPTS,
    expires: accessExpiresAt,
  });
  store.set(REFRESH_TOKEN_COOKIE, tokens.RefreshToken, {
    ...COOKIE_OPTS,
    expires: new Date(Date.now() + REFRESH_TTL_MS),
  });
};

export const deleteSession = async (): Promise<void> => {
  const store = await cookies();
  store.delete(ACCESS_TOKEN_COOKIE);
  store.delete(ID_TOKEN_COOKIE);
  store.delete(REFRESH_TOKEN_COOKIE);
};

export const readSession = async (): Promise<Session | null> => {
  const store = await cookies();
  const idToken = store.get(ID_TOKEN_COOKIE)?.value;
  if (!idToken) return null;

  try {
    const claims = decodeJwt(idToken);
    const sub = typeof claims.sub === 'string' ? claims.sub : null;
    const email = typeof claims.email === 'string' ? claims.email : null;
    const exp = typeof claims.exp === 'number' ? claims.exp : 0;

    if (!sub || !email) return null;
    return { userId: sub, email, expiresAt: exp * 1000 };
  } catch {
    return null;
  }
};

export const getRefreshToken = async (): Promise<string | null> => {
  const store = await cookies();
  return store.get(REFRESH_TOKEN_COOKIE)?.value ?? null;
};
