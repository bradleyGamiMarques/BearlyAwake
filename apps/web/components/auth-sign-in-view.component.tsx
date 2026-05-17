'use client';

import { useActionState, useState } from 'react';
import * as m from 'motion/react-m';

import { useAuthEmailField } from '@/hooks/use-auth-email-field';
import { type AuthActionResult, signInAction } from '@/lib/auth-actions';
import {
  type AuthPasswordRuleChecks,
  type AuthPasswordRuleId,
  allAuthPasswordRuleChecksPassed,
  evaluateAuthPasswordRuleChecks,
} from '@/lib/auth-password-policy';

import AuthActionButton from './auth-action-button.component';
import AuthPanelTextInput from './auth-panel-text-input.component';
import BackButton from './back-button.component';

type AuthSignInViewProps = {
  onBack: () => void;
  onCreateAccount: () => void;
  onForgotPassword: () => void;
};

const initialState: AuthActionResult = { ok: false };

// Sign-in only checks length — anything shorter would short-circuit at API
// Gateway with a generic BAD_REQUEST_BODY. The other rules don't apply
// because we're testing an existing password, not establishing one.
const SIGN_IN_PASSWORD_RULE_IDS = ['length'] as const satisfies readonly AuthPasswordRuleId[];

// Sign-in success doesn't return to the client — signInAction sets cookies
// and calls redirect(). The only state we ever see here is the error case.
const AuthSignInView = ({
  onBack,
  onCreateAccount,
  onForgotPassword,
}: AuthSignInViewProps) => {
  const [state, formAction, isPending] = useActionState(signInAction, initialState);
  const { emailValid, emailFieldProps, resetEmail } = useAuthEmailField();

  // Same shape as sign-up; populated only with the keys in
  // SIGN_IN_PASSWORD_RULE_IDS. passwordHasLengthError gates the inline
  // message so it appears only after blur with content.
  const [passwordRuleChecks, setPasswordRuleChecks] = useState<AuthPasswordRuleChecks>({});
  const [passwordHasLengthError, setPasswordHasLengthError] = useState(false);
  const passwordValid = allAuthPasswordRuleChecksPassed(
    passwordRuleChecks,
    SIGN_IN_PASSWORD_RULE_IDS,
  );

  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-5">
      <BackButton className="-ml-3" onClick={onBack} />

      <div className="space-y-2">
        <h3 className="text-2xl font-bold tracking-tight">Welcome back</h3>
        <p>We&apos;re excited you&apos;re here!</p>
      </div>

      <form
        action={formAction}
        // React 19 auto-resets uncontrolled inputs after a <form action> runs,
        // firing the form's reset event. Clear all derived state here so a
        // sign-in error doesn't leave an enabled submit button above empty
        // email + password inputs (button gating relies on these booleans,
        // not on reading the inputs directly).
        onReset={() => {
          setPasswordRuleChecks({});
          setPasswordHasLengthError(false);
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
          autoComplete="current-password"
          required
          error={passwordHasLengthError ? 'Password must be at least 8 characters.' : undefined}
          onChange={(event) => {
            const checks = evaluateAuthPasswordRuleChecks(
              event.target.value,
              SIGN_IN_PASSWORD_RULE_IDS,
            );
            setPasswordRuleChecks(checks);
            if (checks.length) setPasswordHasLengthError(false);
          }}
          onBlur={(event) => {
            const value = event.target.value;
            const checks = evaluateAuthPasswordRuleChecks(value, SIGN_IN_PASSWORD_RULE_IDS);
            setPasswordHasLengthError(value.length > 0 && !checks.length);
          }}
        />
        <AuthActionButton
          type="submit"
          variant="primary"
          disabled={isPending || !emailValid || !passwordValid}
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
