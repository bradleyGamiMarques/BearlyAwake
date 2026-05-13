// Data access layer for session reads. Two helpers backing the
// public-read / login-to-write pattern:
//
//   getSession()     — returns Session | null. Used by public pages and
//                      the layout header to adapt UI (sign-in link vs
//                      user menu) without redirecting anonymous visitors.
//   requireSession() — returns Session, redirects to /login otherwise.
//                      Used by genuinely protected pages and write
//                      Server Actions. The optional returnTo param
//                      preserves where the user wanted to go.
//
// React's cache() wraps getSession so a single render pass that reads
// the session in multiple places (layout, page, child components) only
// hits the cookie store once.

import { redirect } from 'next/navigation';
import { cache } from 'react';

import { readSession, type Session } from './session';

export const getSession = cache(async (): Promise<Session | null> => {
  return readSession();
});

export const requireSession = async (returnTo?: string): Promise<Session> => {
  const session = await getSession();
  if (!session) {
    const target = returnTo
      ? `/login?return_to=${encodeURIComponent(returnTo)}`
      : '/login';
    redirect(target);
  }
  return session;
};
