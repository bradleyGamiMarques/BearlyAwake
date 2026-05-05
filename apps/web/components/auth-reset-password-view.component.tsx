'use client';

import { useActionState, useEffect } from 'react';

import { type AuthActionResult, resetPasswordAction } from '@/lib/auth-actions';

import AuthActionButton from './auth-action-button.component';
import AuthPanelOtpInput from './auth-panel-otp-input.component';
import AuthPanelTextInput from './auth-panel-text-input.component';
import BackButton from './back-button.component';

type AuthResetPasswordViewProps = {
  email: string;
  onBack: () => void;
  onResetPassword: () => void;
};

const initialState: AuthActionResult = { ok: false };

const AuthResetPasswordView = ({
  email,
  onBack,
  onResetPassword,
}: AuthResetPasswordViewProps) => {
  const [state, formAction, isPending] = useActionState(resetPasswordAction, initialState);

  useEffect(() => {
    if (state.ok) {
      onResetPassword();
    }
  }, [state, onResetPassword]);

  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-5">
      <BackButton className="-ml-3" onClick={onBack} />

      <div className="space-y-2">
        <h3 className="text-2xl font-bold tracking-tight">
          Choose a new password
        </h3>
        <p>
          Enter the code we sent to{' '}
          <span className="font-semibold">{email || 'your email'}</span> along
          with your new password.
        </p>
      </div>

      <form action={formAction} className="flex flex-col gap-4">
        {state.error ? (
          <p role="alert" className="rounded-md bg-red-500/10 px-3 py-2 text-sm text-red-300">
            {state.error.message}
          </p>
        ) : null}
        <input type="hidden" name="email" defaultValue={email} />
        <AuthPanelOtpInput name="code" focusOnMount />
        <AuthPanelTextInput
          label="New password"
          name="new_password"
          type="password"
          autoComplete="new-password"
          required
        />
        <AuthActionButton
          type="submit"
          variant="primary"
          disabled={isPending}
          className="mt-2"
        >
          {isPending ? 'Resetting…' : 'Reset password'}
        </AuthActionButton>
      </form>
    </div>
  );
};

export default AuthResetPasswordView;
