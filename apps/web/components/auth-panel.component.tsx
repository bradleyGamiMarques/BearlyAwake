'use client';

import { useCallback, useRef, useState } from 'react';
import { AnimatePresence } from 'motion/react';
import type { Variants } from 'motion/react';
import * as m from 'motion/react-m';

import AuthConfirmSignupView from './auth-confirm-signup-view.component';
import AuthCreateAccountView from './auth-create-account-view.component';
import AuthForgotPasswordView from './auth-forgot-password-view.component';
import AuthLandingView from './auth-landing-view.component';
import AuthResetPasswordView from './auth-reset-password-view.component';
import AuthSignInView from './auth-sign-in-view.component';

type AuthPanelView =
  | 'landing'
  | 'sign-in'
  | 'sign-up'
  | 'confirm-signup'
  | 'forgot-password'
  | 'reset-password';

// Depth in the auth flow, used to derive slide direction: navigating to a
// higher depth slides forward, lower slides backward. sign-in and sign-up
// share depth 1 because they're siblings; confirm-signup and forgot-password
// share depth 2 as forward steps from those.
const VIEW_DEPTH: Record<AuthPanelView, number> = {
  landing: 0,
  'sign-in': 1,
  'sign-up': 1,
  'confirm-signup': 2,
  'forgot-password': 2,
  'reset-password': 3,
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
  const [pendingEmail, setPendingEmail] = useState('');
  const [contentHeight, setContentHeight] = useState<number | 'auto'>('auto');
  const observerRef = useRef<ResizeObserver | null>(null);

  // Ref callback re-fires when AnimatePresence swaps the keyed child, so the
  // observer always tracks the currently mounted view.
  const measureRef = useCallback((node: HTMLDivElement | null) => {
    observerRef.current?.disconnect();
    observerRef.current = null;
    if (!node) return;
    const observer = new ResizeObserver((entries) => {
      const entry = entries[0];
      if (!entry) return;
      const blockSize =
        entry.borderBoxSize?.[0]?.blockSize ?? node.offsetHeight;
      setContentHeight(blockSize);
    });
    observer.observe(node);
    observerRef.current = observer;
  }, []);

  const navigate = (next: AuthPanelView) => {
    const nextDepth = VIEW_DEPTH[next];
    const currentDepth = VIEW_DEPTH[view];
    setDirection(
      nextDepth > currentDepth ? 1 : nextDepth < currentDepth ? -1 : 0,
    );
    setView(next);
  };

  return (
    <m.div
      className="bg-panel-primary w-full max-w-md overflow-hidden rounded-2xl shadow-xl ring-1 ring-white/10"
      animate={{ height: contentHeight }}
      transition={{ duration: 0.3, ease: 'easeOut' }}
      initial={false}
    >
      {/* initial=false skips the entrance animation on page load. mode="wait" runs exit fully before enter starts. */}
      <AnimatePresence mode="wait" custom={direction} initial={false}>
        <m.div
          key={view}
          ref={measureRef}
          custom={direction}
          variants={viewVariants}
          initial="enter"
          animate="center"
          exit="exit"
          className="flex flex-col gap-5 pt-4 pr-8 pb-8 pl-8"
        >
          {view === 'landing' ? (
            <AuthLandingView
              onSignIn={() => navigate('sign-in')}
              onSignUp={() => navigate('sign-up')}
            />
          ) : null}

          {view === 'sign-in' ? (
            <AuthSignInView
              onBack={() => navigate('landing')}
              onCreateAccount={() => navigate('sign-up')}
              onForgotPassword={() => navigate('forgot-password')}
            />
          ) : null}

          {view === 'sign-up' ? (
            <AuthCreateAccountView
              onBack={() => navigate('landing')}
              onSignIn={() => navigate('sign-in')}
              onSubmit={(email) => {
                setPendingEmail(email);
                navigate('confirm-signup');
              }}
            />
          ) : null}

          {view === 'confirm-signup' ? (
            <AuthConfirmSignupView
              email={pendingEmail}
              onBack={() => navigate('sign-up')}
              onConfirm={() => navigate('sign-in')}
              onResendCode={() => {}}
            />
          ) : null}

          {view === 'forgot-password' ? (
            <AuthForgotPasswordView
              onBack={() => navigate('sign-in')}
              onRequestCode={(email) => {
                setPendingEmail(email);
                navigate('reset-password');
              }}
            />
          ) : null}

          {view === 'reset-password' ? (
            <AuthResetPasswordView
              email={pendingEmail}
              onBack={() => navigate('forgot-password')}
              onResetPassword={() => navigate('sign-in')}
            />
          ) : null}
        </m.div>
      </AnimatePresence>
    </m.div>
  );
};

export default AuthPanel;
