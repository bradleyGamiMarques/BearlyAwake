'use client';

import type { ReactNode } from 'react';
import { LazyMotion } from 'motion/react';

const loadFeatures = () => import('@/app/features').then((res) => res.default);

type LoginMotionProviderProps = {
  children: ReactNode;
};

const LoginMotionProvider = ({ children }: LoginMotionProviderProps) => {
  return (
    <LazyMotion strict features={loadFeatures}>
      {children}
    </LazyMotion>
  );
};

export default LoginMotionProvider;
