'use client';

import type { ReactNode } from 'react';
import { LazyMotion } from 'motion/react';

const loadFeatures = () => import('@/app/features').then((res) => res.default);

type MotionProviderProps = {
  children: ReactNode;
};

const MotionProvider = ({ children }: MotionProviderProps) => {
  return (
    <LazyMotion strict features={loadFeatures}>
      {children}
    </LazyMotion>
  );
};

export default MotionProvider;
