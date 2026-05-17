'use client';

import { useActionState, useEffect, useState } from 'react';
import * as m from 'motion/react-m';

import { useAuthEmailField } from '@/hooks/use-auth-email-field';
import { type AuthActionResult, signUpAction } from '@/lib/auth-actions';
import {
  type AuthPasswordRuleChecks,
  type AuthPasswordRuleId,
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

// Sign-up enforces the full Cognito policy on the new password; the
// requirements checklist below is rendered against this same set.
const SIGN_UP_PASSWORD_RULE_IDS = [
  'length',
  'lowercase',
  'uppercase',
  'number',
  'symbol',
] as const satisfies readonly AuthPasswordRuleId[];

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
  const passwordReady = allAuthPasswordRuleChecksPassed(
    passwordRuleChecks,
    SIGN_UP_PASSWORD_RULE_IDS,
  );

  const { emailValid, emailFieldProps, resetEmail } = useAuthEmailField();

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

      <form
        action={formAction}
        // React 19 auto-resets uncontrolled inputs after a <form action> runs,
        // firing the form's reset event. Clearing the derived state here keeps
        // the requirements panel and the email-validity flag in sync with the
        // now-empty inputs — without this, a Lambda error leaves an all-green
        // checklist and an enabled submit button sitting above empty fields.
        onReset={() => {
          setPasswordRuleChecks({});
          resetEmail();
        }}
        className="flex flex-col gap-4"
      >
        {state.error ? (
          <m.p
            role="alert"
            initial={{ opacity: 0, y: -4 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.2, ease: 'easeOut' }}
            className="rounded-md bg-red-500/10 px-3 py-2 text-sm text-red-300"
          >
            {state.error.message}
          </m.p>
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
          autoComplete="new-password"
          required
          onChange={(event) =>
            setPasswordRuleChecks(
              evaluateAuthPasswordRuleChecks(event.target.value, SIGN_UP_PASSWORD_RULE_IDS),
            )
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
