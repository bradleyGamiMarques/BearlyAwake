'use client';

import { useFormStatus } from 'react-dom';

import { signOutAction } from '@/lib/auth-actions';

import AuthActionButton from './auth-action-button.component';

// useFormStatus has to live inside a child of the form, not on the form
// itself — that's how React decides which form's pending state to report.
const AuthSignOutSubmit = () => {
  const { pending } = useFormStatus();
  return (
    <AuthActionButton type="submit" disabled={pending}>
      {pending ? 'Signing out…' : 'Sign out'}
    </AuthActionButton>
  );
};

const AuthSignOutButton = () => (
  <form action={signOutAction}>
    <AuthSignOutSubmit />
  </form>
);

export default AuthSignOutButton;
