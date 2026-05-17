'use client';

import { useActionState, useEffect, useState } from 'react';
import * as m from 'motion/react-m';

import { useResendCooldown } from '@/hooks/use-resend-cooldown';
import {
  type AuthActionResult,
  confirmSignUpAction,
  resendConfirmationAction,
} from '@/lib/auth-actions';

import AuthActionButton from './auth-action-button.component';
import AuthPanelOtpInput from './auth-panel-otp-input.component';
import BackButton from './back-button.component';

type AuthConfirmSignupViewProps = {
  email: string;
  onBack: () => void;
  onConfirm: () => void;
};

const initialState: AuthActionResult = { ok: false };

const AuthConfirmSignupView = ({
  email,
  onBack,
  onConfirm,
}: AuthConfirmSignupViewProps) => {
  const [confirmState, confirmAction, isConfirming] = useActionState(
    confirmSignUpAction,
    initialState,
  );
  const [resendState, resendAction, isResending] = useActionState(
    resendConfirmationAction,
    initialState,
  );
  // Track only completeness — the code value lives in AuthPanelOtpInput
  // and reaches the Server Action via the form's FormData on submit.
  const [codeReady, setCodeReady] = useState(false);

  // Client-side gating on the resend button. Cognito enforces the real
  // rate limit; this just stops a user from accidentally tripping it.
  const resendCooldown = useResendCooldown();

  useEffect(() => {
    if (confirmState.ok) {
      onConfirm();
    }
  }, [confirmState, onConfirm]);

  // Resend has no view transition — it just refires the email. The success
  // case shows a small inline confirmation; the error case shares the same
  // banner slot as confirm errors below.
  const error = confirmState.error ?? resendState.error;

  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-5">
      <BackButton className="-ml-3" onClick={onBack} />

      <div className="space-y-2">
        <h3 className="text-2xl font-bold tracking-tight">Check your email</h3>
        <p>
          We sent a 6-digit code to{' '}
          <span className="font-semibold">{email || 'your email'}</span>. Enter
          it below to verify your account.
        </p>
      </div>

      {error ? (
        <m.p
          role="alert"
          initial={{ opacity: 0, y: -4 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.2, ease: 'easeOut' }}
          className="rounded-md bg-red-500/10 px-3 py-2 text-sm text-red-300"
        >
          {error.message}
        </m.p>
      ) : null}
      {resendState.ok && !resendState.error ? (
        <p role="status" className="rounded-md bg-emerald-500/10 px-3 py-2 text-sm text-emerald-300">
          New code sent.
        </p>
      ) : null}

      <form action={confirmAction} className="flex flex-col gap-4">
        <input type="hidden" name="email" defaultValue={email} />
        <AuthPanelOtpInput name="code" focusOnMount onValidityChange={setCodeReady} />
        <AuthActionButton
          type="submit"
          variant="primary"
          disabled={isConfirming || !codeReady}
          className="mt-2"
        >
          {isConfirming ? 'Verifying…' : 'Verify account'}
        </AuthActionButton>
      </form>

      <form action={resendAction} onSubmit={() => resendCooldown.trigger()}>
        <input type="hidden" name="email" defaultValue={email} />
        <AuthActionButton
          type="submit"
          disabled={isResending || resendCooldown.isCooling}
          className="w-full"
        >
          {isResending
            ? 'Sending…'
            : resendCooldown.isCooling
              ? `Resend in ${resendCooldown.remaining}s`
              : 'Resend code'}
        </AuthActionButton>
      </form>
    </div>
  );
};

export default AuthConfirmSignupView;
