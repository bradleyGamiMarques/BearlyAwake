'use client';

import type { ReactNode } from 'react';
import { createContext, useEffect } from 'react';
import { LazyMotion } from 'motion/react';

const loadFeatures = () => import('@/app/features').then((res) => res.default);

const FIRST_VISIT_COOKIE = 'login-animated';

export const FirstVisitContext = createContext<boolean>(true);

type LoginMotionProviderProps = {
  children: ReactNode;
  isFirstVisit: boolean;
};

const LoginMotionProvider = ({
  children,
  isFirstVisit,
}: LoginMotionProviderProps) => {
  useEffect(() => {
    if (isFirstVisit) {
      // Session cookie (no Max-Age) — clears when browser closes.
      // Secure only on HTTPS so localhost dev still works.
      const secure = window.location.protocol === 'https:' ? '; Secure' : '';
      document.cookie = `${FIRST_VISIT_COOKIE}=1; path=/; SameSite=Lax${secure}`;
    }
  }, [isFirstVisit]);

  return (
    <LazyMotion strict features={loadFeatures}>
      <FirstVisitContext.Provider value={isFirstVisit}>
        {children}
      </FirstVisitContext.Provider>
    </LazyMotion>
  );
};

export default LoginMotionProvider;
