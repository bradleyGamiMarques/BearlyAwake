'use client';

import { useActionState, useEffect, useState } from 'react';

import { type AuthActionResult, signUpAction } from '@/lib/auth-actions';
import { isAuthEmailValid } from '@/lib/auth-email-policy';
import {
  type AuthPasswordRuleChecks,
  allAuthPasswordRuleChecksPassed,
  evaluateAuthPasswordRuleChecks,
} from '@/lib/auth-password-policy';

import AuthActionButton from './auth-action-button.component';
import AuthPanelTextInput from './auth-panel-text-input.component';
import AuthPasswordRequirements from './auth-password-requirements.component';
import BackButton from './back-button.component';

type AuthCreateAccountViewProps = {
  onBack: () => void;
  onSignIn: () => void;
  onSubmit: (email: string) => void;
};

const initialState: AuthActionResult = { ok: false };

const AuthCreateAccountView = ({
  onBack,
  onSignIn,
  onSubmit,
}: AuthCreateAccountViewProps) => {
  const [state, formAction, isPending] = useActionState(signUpAction, initialState);

  // Track only the per-rule pass/fail booleans, never the password itself —
  // the password value stays in the DOM input and goes straight from the
  // form's FormData to the Server Action without being copied into React state.
  const [passwordRuleChecks, setPasswordRuleChecks] = useState<AuthPasswordRuleChecks>({});
  const passwordReady = allAuthPasswordRuleChecksPassed(passwordRuleChecks);

  // Email validation mirrors the password approach — only the validity flag
  // and a "show error?" flag live in state, never the email string itself.
  // emailTouched gates the inline error so the user isn't told their email is
  // invalid while they're still mid-typing the first character.
  const [emailValid, setEmailValid] = useState(false);
  const [emailHasFormatError, setEmailHasFormatError] = useState(false);

  // Bridge to the auth-panel: on successful sign-up, hand the email up so
  // the panel can navigate to confirm-signup with the email prefilled.
  useEffect(() => {
    if (state.ok && state.email) {
      onSubmit(state.email);
    }
  }, [state, onSubmit]);

  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-5">
      <BackButton className="-ml-3" onClick={onBack} />

      <div className="space-y-2">
        <h3 className="text-2xl font-bold tracking-tight">
          Welcome to BearlyAwake
        </h3>
        <p>We&apos;re excited to meet you!</p>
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
          error={emailHasFormatError ? 'Enter a valid email address.' : undefined}
          onChange={(event) => {
            const value = event.target.value;
            const valid = isAuthEmailValid(value);
            setEmailValid(valid);
            // Clear the inline error as soon as the user has typed something
            // valid, so they get instant positive feedback while fixing it.
            if (valid) setEmailHasFormatError(false);
          }}
          onBlur={(event) => {
            const value = event.target.value;
            // Don't show the format error for an empty field — required
            // handles that on submit.
            setEmailHasFormatError(value.length > 0 && !isAuthEmailValid(value));
          }}
        />
        <AuthPanelTextInput
          label="Password"
          name="password"
          type="password"
          autoComplete="new-password"
          required
          onChange={(event) =>
            setPasswordRuleChecks(evaluateAuthPasswordRuleChecks(event.target.value))
          }
        />
        <AuthPasswordRequirements checks={passwordRuleChecks} />
        <AuthActionButton
          type="submit"
          variant="primary"
          disabled={isPending || !emailValid || !passwordReady}
          className="mt-2"
        >
          {isPending ? 'Creating account…' : 'Create account'}
        </AuthActionButton>
      </form>

      <div className="text-foreground-secondary flex items-center gap-3 text-xs">
        <div className="h-px flex-1 bg-white/15" />
        <span>or</span>
        <div className="h-px flex-1 bg-white/15" />
      </div>

      <p className="text-center text-sm">
        Already have an account?{' '}
        <button
          type="button"
          onClick={onSignIn}
          className="rounded font-semibold underline underline-offset-2 hover:cursor-pointer focus-visible:ring-2 focus-visible:ring-white/40 focus-visible:outline-none"
        >
          Sign in
        </button>
      </p>
    </div>
  );
};

export default AuthCreateAccountView;
