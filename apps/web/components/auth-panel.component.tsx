'use client';

import { useState } from 'react';

import AuthLandingView from './auth-landing-view.component';
import SignInView from './sign-in-view.component';

type AuthPanelView = 'landing' | 'sign-in' | 'sign-up' | 'confirm';
const AuthPanel = () => {
  const [view, setView] = useState<AuthPanelView>('landing');

  return (
    <div className="bg-panel-primary flex h-full w-full max-w-md flex-col gap-5 rounded-2xl pt-4 pr-8 pb-8 pl-8 shadow-xl ring-1 ring-white/10">
      {view === 'landing' ? (
        <AuthLandingView
          onSignIn={() => setView('sign-in')}
          onSignUp={() => setView('sign-up')}
        />
      ) : null}
      {view === 'sign-in' ? (
        <SignInView onBack={() => setView('landing')} />
      ) : null}
    </div>
  );
};

export default AuthPanel;
