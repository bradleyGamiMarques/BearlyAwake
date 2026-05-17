'use client';

import { useActionState, useEffect, useState } from 'react';
import * as m from 'motion/react-m';

import { type AuthActionResult, resetPasswordAction } from '@/lib/auth-actions';
import {
  type AuthPasswordRuleChecks,
  type AuthPasswordRuleId,
  allAuthPasswordRuleChecksPassed,
  evaluateAuthPasswordRuleChecks,
} from '@/lib/auth-password-policy';

import AuthActionButton from './auth-action-button.component';
import AuthPanelOtpInput from './auth-panel-otp-input.component';
import AuthPanelTextInput from './auth-panel-text-input.component';
import AuthPasswordRequirements from './auth-password-requirements.component';
import BackButton from './back-button.component';

type AuthResetPasswordViewProps = {
  email: string;
  onBack: () => void;
  onResetPassword: () => void;
};

const initialState: AuthActionResult = { ok: false };

// Reset-password establishes a new password against the full Cognito policy
// — same rule set as sign-up.
const RESET_PASSWORD_RULE_IDS = [
  'length',
  'lowercase',
  'uppercase',
  'number',
  'symbol',
] as const satisfies readonly AuthPasswordRuleId[];

const AuthResetPasswordView = ({
  email,
  onBack,
  onResetPassword,
}: AuthResetPasswordViewProps) => {
  const [state, formAction, isPending] = useActionState(resetPasswordAction, initialState);

  // Code value stays inside AuthPanelOtpInput; password value stays in the
  // DOM input. We only retain derived booleans.
  const [codeReady, setCodeReady] = useState(false);
  const [passwordRuleChecks, setPasswordRuleChecks] = useState<AuthPasswordRuleChecks>({});
  const passwordReady = allAuthPasswordRuleChecksPassed(
    passwordRuleChecks,
    RESET_PASSWORD_RULE_IDS,
  );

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

      <form
        action={formAction}
        // React 19 auto-resets uncontrolled inputs after a <form action> runs,
        // firing the form's reset event. Clearing passwordRuleChecks here keeps
        // the requirements panel in sync with the now-empty password input —
        // without this, a Lambda error leaves an all-green checklist sitting
        // above an empty field.
        onReset={() => setPasswordRuleChecks({})}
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
        <input type="hidden" name="email" defaultValue={email} />
        <AuthPanelOtpInput name="code" focusOnMount onValidityChange={setCodeReady} />
        <AuthPanelTextInput
          label="New password"
          name="new_password"
          type="password"
          autoComplete="new-password"
          required
          onChange={(event) =>
            setPasswordRuleChecks(
              evaluateAuthPasswordRuleChecks(event.target.value, RESET_PASSWORD_RULE_IDS),
            )
          }
        />
        <AuthPasswordRequirements checks={passwordRuleChecks} />
        <AuthActionButton
          type="submit"
          variant="primary"
          disabled={isPending || !codeReady || !passwordReady}
          className="mt-2"
        >
          {isPending ? 'Resetting…' : 'Reset password'}
        </AuthActionButton>
      </form>
    </div>
  );
};

export default AuthResetPasswordView;
