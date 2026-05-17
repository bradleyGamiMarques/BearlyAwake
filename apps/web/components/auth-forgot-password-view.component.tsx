'use client';

import { useActionState, useEffect } from 'react';
import * as m from 'motion/react-m';

import { useAuthEmailField } from '@/hooks/use-auth-email-field';
import { type AuthActionResult, forgotPasswordAction } from '@/lib/auth-actions';

import AuthActionButton from './auth-action-button.component';
import AuthPanelTextInput from './auth-panel-text-input.component';
import BackButton from './back-button.component';

type AuthForgotPasswordViewProps = {
  onBack: () => void;
  onRequestCode: (email: string) => void;
};

const initialState: AuthActionResult = { ok: false };

const AuthForgotPasswordView = ({
  onBack,
  onRequestCode,
}: AuthForgotPasswordViewProps) => {
  const [state, formAction, isPending] = useActionState(forgotPasswordAction, initialState);
  const { emailValid, emailFieldProps, resetEmail } = useAuthEmailField();

  useEffect(() => {
    if (state.ok && state.email) {
      onRequestCode(state.email);
    }
  }, [state, onRequestCode]);

  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-5">
      <BackButton className="-ml-3" onClick={onBack} />

      <div className="space-y-2">
        <h3 className="text-2xl font-bold tracking-tight">Reset password</h3>
        <p>
          Enter the email tied to your account and we&apos;ll send you a code
          to reset your password.
        </p>
      </div>

      <form
        action={formAction}
        // React 19 auto-resets uncontrolled inputs after a <form action> runs,
        // firing the form's reset event. Clear emailValid here so a Lambda
        // error doesn't leave an enabled submit button above an empty field.
        onReset={resetEmail}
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
        <AuthActionButton
          type="submit"
          variant="primary"
          disabled={isPending || !emailValid}
          className="mt-2"
        >
          {isPending ? 'Sending…' : 'Send reset code'}
        </AuthActionButton>
      </form>
    </div>
  );
};

export default AuthForgotPasswordView;
