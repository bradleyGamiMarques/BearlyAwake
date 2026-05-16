import { describe, expect, it } from 'vitest';

import { AUTH_REFRESH_WINDOW_MS } from './auth-cookies';
import { decideRefresh, hasValidSession } from './auth-refresh';

// Hand-construct an id-token-shaped JWS so we exercise the same
// decodeJwt path the production middleware uses. jose.decodeJwt does
// not verify signatures, so any signature segment works — `signature`
// keeps the intent visible.
const makeIdToken = (payload: Record<string, unknown>): string => {
  const header = Buffer.from(
    JSON.stringify({ alg: 'RS256', typ: 'JWT' }),
  ).toString('base64url');
  const body = Buffer.from(JSON.stringify(payload)).toString('base64url');
  return `${header}.${body}.signature`;
};

// Fixed reference clock so outcomes don't depend on when the suite
// runs — Date.now() would make these flaky and would couple test
// failures to the wall clock. The specific value is arbitrary; any
// plausible epoch-ms works. This one (~2023-11-14, a round 10-digit
// Unix second) is easy to eyeball in failure messages.
const NOW = 1_700_000_000_000;
const ONE_HOUR = 60 * 60 * 1000;

describe('decideRefresh', () => {
  it('returns noop when the id token cookie is missing', () => {
    const got = decideRefresh(undefined, 'refresh-token', NOW);
    expect(got).toEqual({ action: 'noop' });
  });

  it('returns noop when the refresh token cookie is missing', () => {
    const idToken = makeIdToken({
      'cognito:username': 'a1b2c3d4',
      exp: Math.floor((NOW + ONE_HOUR) / 1000),
    });
    const got = decideRefresh(idToken, undefined, NOW);
    expect(got).toEqual({ action: 'noop' });
  });

  it('returns noop when the id token is malformed', () => {
    const got = decideRefresh('not-a-jwt', 'refresh-token', NOW);
    expect(got).toEqual({ action: 'noop' });
  });

  it('returns noop when cognito:username is missing', () => {
    const idToken = makeIdToken({
      sub: 'a1b2c3d4',
      exp: Math.floor((NOW + ONE_HOUR) / 1000),
    });
    const got = decideRefresh(idToken, 'refresh-token', NOW);
    expect(got).toEqual({ action: 'noop' });
  });

  it('returns noop when exp claim is missing', () => {
    const idToken = makeIdToken({
      'cognito:username': 'a1b2c3d4',
    });
    const got = decideRefresh(idToken, 'refresh-token', NOW);
    expect(got).toEqual({ action: 'noop' });
  });

  it('returns noop when access token is far from expiry', () => {
    // exp 1 hour out; refresh window is 5 minutes — well outside.
    const idToken = makeIdToken({
      'cognito:username': 'a1b2c3d4',
      exp: Math.floor((NOW + ONE_HOUR) / 1000),
    });
    const got = decideRefresh(idToken, 'refresh-token', NOW);
    expect(got).toEqual({ action: 'noop' });
  });

  it('refreshes when within the refresh window', () => {
    // exp in 2 minutes — inside the 5-minute window.
    const idToken = makeIdToken({
      'cognito:username': 'a1b2c3d4',
      exp: Math.floor((NOW + 2 * 60 * 1000) / 1000),
    });
    const got = decideRefresh(idToken, 'refresh-token-xyz', NOW);
    expect(got).toEqual({
      action: 'refresh',
      refreshToken: 'refresh-token-xyz',
      username: 'a1b2c3d4',
    });
  });

  it('refreshes when the access token has already expired', () => {
    // exp 10 minutes ago. User came back from a long idle period with
    // a still-valid refresh token; middleware should rotate the access
    // pair, not bounce them to /login.
    const idToken = makeIdToken({
      'cognito:username': 'a1b2c3d4',
      exp: Math.floor((NOW - 10 * 60 * 1000) / 1000),
    });
    const got = decideRefresh(idToken, 'refresh-token-xyz', NOW);
    expect(got).toEqual({
      action: 'refresh',
      refreshToken: 'refresh-token-xyz',
      username: 'a1b2c3d4',
    });
  });

  it('refreshes exactly at the window boundary', () => {
    // exp at exactly now + window. Use > (strict) in the impl so this
    // case refreshes — pinning the boundary prevents a future tweak
    // from accidentally flipping to >= and shifting the trigger.
    const idToken = makeIdToken({
      'cognito:username': 'a1b2c3d4',
      exp: Math.floor((NOW + AUTH_REFRESH_WINDOW_MS) / 1000),
    });
    const got = decideRefresh(idToken, 'refresh-token-xyz', NOW);
    expect(got).toEqual({
      action: 'refresh',
      refreshToken: 'refresh-token-xyz',
      username: 'a1b2c3d4',
    });
  });
});

describe('hasValidSession', () => {
  it('returns false when the id token cookie is missing', () => {
    const got = hasValidSession(undefined, NOW);
    const want = false;
    expect(got).toBe(want);
  });

  it('returns false when the id token is malformed', () => {
    const idToken = 'not-a-jwt';
    const got = hasValidSession(idToken, NOW);
    const want = false;
    expect(got).toBe(want);
  });

  it('returns false when the exp claim is missing', () => {
    const idToken = makeIdToken({
      'cognito:username': 'a1b2c3d4',
    });
    const got = hasValidSession(idToken, NOW);
    const want = false;
    expect(got).toBe(want);
  });

  it('returns false when the exp claim is not a number', () => {
    const idToken = makeIdToken({
      'cognito:username': 'a1b2c3d4',
      exp: 'not-a-number',
    });
    const got = hasValidSession(idToken, NOW);
    const want = false;
    expect(got).toBe(want);
  });

  it('returns false when the id token has already expired', () => {
    const idToken = makeIdToken({
      'cognito:username': 'a1b2c3d4',
      exp: Math.floor((NOW - 2 * 60 * 1000) / 1000),
    });
    const got = hasValidSession(idToken, NOW);
    const want = false;
    expect(got).toBe(want);
  });

  it('returns true when the id token has a future exp', () => {
    const idToken = makeIdToken({
      'cognito:username': 'a1b2c3d4',
      exp: Math.floor((NOW + ONE_HOUR) / 1000),
    });
    const got = hasValidSession(idToken, NOW);
    const want = true;
    expect(got).toBe(want);
  });

  it('returns false at exactly the exp boundary', () => {
    const idToken = makeIdToken({
      'cognito:username': 'a1b2c3d4',
      exp: Math.floor(NOW / 1000),
    });
    const got = hasValidSession(idToken, NOW);
    const want = false;
    expect(got).toBe(want);
  });
});
