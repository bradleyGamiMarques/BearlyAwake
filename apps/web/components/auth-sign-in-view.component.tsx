'use client';

import { useActionState } from 'react';

import { useAuthEmailField } from '@/hooks/use-auth-email-field';
import { type AuthActionResult, signInAction } from '@/lib/auth-actions';

import AuthActionButton from './auth-action-button.component';
import AuthPanelTextInput from './auth-panel-text-input.component';
import BackButton from './back-button.component';

type AuthSignInViewProps = {
  onBack: () => void;
  onCreateAccount: () => void;
  onForgotPassword: () => void;
};

const initialState: AuthActionResult = { ok: false };

// Sign-in success doesn't return to the client — signInAction sets cookies
// and calls redirect(). The only state we ever see here is the error case.
const AuthSignInView = ({
  onBack,
  onCreateAccount,
  onForgotPassword,
}: AuthSignInViewProps) => {
  const [state, formAction, isPending] = useActionState(signInAction, initialState);
  const { emailValid, emailFieldProps } = useAuthEmailField();

  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-5">
      <BackButton className="-ml-3" onClick={onBack} />

      <div className="space-y-2">
        <h3 className="text-2xl font-bold tracking-tight">Welcome back</h3>
        <p>We&apos;re excited you&apos;re here!</p>
      </div>

      <form action={formAction} className="flex flex-col gap-4">
        {state.error ? (
          <p role="alert" className="rounded-md bg-red-500/10 px-3 py-2 text-sm text-red-300">
            {state.error.message}
          </p>
        ) : null}
        <AuthPanelTextInput
          label="Email"
          name="email"
          type="email"
          autoComplete="email"
          required
          {...emailFieldProps}
        />
        <AuthPanelTextInput
          label="Password"
          name="password"
          type="password"
          autoComplete="current-password"
          required
        />
        <AuthActionButton
          type="submit"
          variant="primary"
          disabled={isPending || !emailValid}
          className="mt-2"
        >
          {isPending ? 'Signing in…' : 'Sign in'}
        </AuthActionButton>
        <AuthActionButton type="button" onClick={onForgotPassword}>
          Forgot password?
        </AuthActionButton>
      </form>

      <div className="text-foreground-secondary flex items-center gap-3 text-xs">
        <div className="h-px flex-1 bg-white/15" />
        <span>or</span>
        <div className="h-px flex-1 bg-white/15" />
      </div>

      <p className="text-center text-sm">
        Don&apos;t have an account?{' '}
        <button
          type="button"
          onClick={onCreateAccount}
          className="rounded font-semibold underline underline-offset-2 hover:cursor-pointer focus-visible:ring-2 focus-visible:ring-white/40 focus-visible:outline-none"
        >
          Create account
        </button>
      </p>
    </div>
  );
};

export default AuthSignInView;
