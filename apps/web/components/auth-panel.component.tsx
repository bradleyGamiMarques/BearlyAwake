'use client';

import { useState } from 'react';
import { AnimatePresence } from 'motion/react';
import type { Variants } from 'motion/react';
import * as m from 'motion/react-m';

import AuthCreateAccountView from './auth-create-account-view.component';
import AuthLandingView from './auth-landing-view.component';
import AuthSignInView from './auth-sign-in-view.component';

type AuthPanelView = 'landing' | 'sign-in' | 'sign-up' | 'confirm';

// Depth in the auth flow, used to derive slide direction: navigating to a
// higher depth slides forward, lower slides backward. sign-in and sign-up
// share depth 1 because they're siblings.
const VIEW_DEPTH: Record<AuthPanelView, number> = {
  landing: 0,
  'sign-in': 1,
  'sign-up': 1,
  confirm: 2,
};

// Exit timing is 0.1 seconds faster than entrance timing. Older content gets
// out of the way faster for newer content. Direction 0 = sibling crossfade
// (e.g. sign-in <-> create-account), no slide.
const viewVariants: Variants = {
  enter: (direction: number) => ({
    opacity: 0,
    x: direction === 0 ? 0 : direction > 0 ? 12 : -12,
  }),
  center: {
    opacity: 1,
    x: 0,
    transition: { duration: 0.3, ease: 'easeOut' },
  },
  exit: (direction: number) => ({
    opacity: 0,
    x: direction === 0 ? 0 : direction > 0 ? -12 : 12,
    transition: { duration: 0.2, ease: 'easeIn' },
  }),
};

const AuthPanel = () => {
  const [view, setView] = useState<AuthPanelView>('landing');
  const [direction, setDirection] = useState(0);

  const navigate = (next: AuthPanelView) => {
    const nextDepth = VIEW_DEPTH[next];
    const currentDepth = VIEW_DEPTH[view];
    setDirection(
      nextDepth > currentDepth ? 1 : nextDepth < currentDepth ? -1 : 0,
    );
    setView(next);
  };

  return (
    <div className="bg-panel-primary flex h-full min-h-[470px] w-full max-w-md flex-col rounded-2xl pt-4 pr-8 pb-8 pl-8 shadow-xl ring-1 ring-white/10">
      {/* initial=false skips the entrance animation on page load. mode="wait" runs exit fully before enter starts. */}
      <AnimatePresence mode="wait" custom={direction} initial={false}>
        <m.div
          key={view}
          custom={direction}
          variants={viewVariants}
          initial="enter"
          animate="center"
          exit="exit"
          className="flex flex-col gap-5"
        >
          {view === 'landing' ? (
            <AuthLandingView
              onSignIn={() => navigate('sign-in')}
              onSignUp={() => navigate('sign-up')}
            />
          ) : null}

          {view === 'sign-in' ? (
            <AuthSignInView onBack={() => navigate('landing')} />
          ) : null}

          {view === 'sign-up' ? (
            <AuthCreateAccountView
              onBack={() => navigate('landing')}
              onSignIn={() => navigate('sign-in')}
            />
          ) : null}
        </m.div>
      </AnimatePresence>
    </div>
  );
};

export default AuthPanel;
