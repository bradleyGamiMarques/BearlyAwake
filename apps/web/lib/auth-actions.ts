'use server';

// Server Actions backing the auth-panel views. Each action reads a form,
// calls the auth-api, and either returns an AuthActionResult for the
// view to render (errors, or "advance to next view" data) or sets cookies
// and redirects (sign-in / sign-out).
//
// useActionState (React 19) on the client side wires the form to one of
// these actions and tracks the state across submissions.
//
// Validation: each missing field returns a distinct MISSING_<FIELD> error
// so the UI can highlight the exact input that failed instead of showing
// a generic "all required" message.

import { redirect } from 'next/navigation';

import { ApiError, apiPost } from './api-client';
import {
  type AuthTokens,
  createSession,
  deleteSession,
  getRefreshToken,
} from './session';

export type AuthActionResult = {
  ok: boolean;
  error?: { code: string; message: string };
  // Forwarded from sign-up → confirm-signup and forgot-password → reset-password
  // so the next view can prefill the email field without re-asking the user.
  email?: string;
};

const trim = (value: FormDataEntryValue | null): string =>
  typeof value === 'string' ? value.trim() : '';

const fieldError = (code: string, message: string): AuthActionResult => ({
  ok: false,
  error: { code, message },
});

const errorFrom = (err: unknown): AuthActionResult => {
  if (err instanceof ApiError) {
    return { ok: false, error: { code: err.code, message: err.message } };
  }
  // Re-throw redirect / framework errors so Next.js can handle them.
  throw err;
};

interface SignUpResponseBody {
  user_sub?: string;
  user_confirmed?: boolean;
}

export const signUpAction = async (
  _prev: AuthActionResult,
  formData: FormData,
): Promise<AuthActionResult> => {
  const email = trim(formData.get('email'));
  const password = trim(formData.get('password'));

  if (!email) return fieldError('MISSING_EMAIL', 'Email is required.');
  if (!password) return fieldError('MISSING_PASSWORD', 'Password is required.');

  try {
    await apiPost<SignUpResponseBody>('/auth/sign-up', { email, password });
    return { ok: true, email };
  } catch (err) {
    return errorFrom(err);
  }
};

export const confirmSignUpAction = async (
  _prev: AuthActionResult,
  formData: FormData,
): Promise<AuthActionResult> => {
  const email = trim(formData.get('email'));
  const code = trim(formData.get('code'));

  if (!email) return fieldError('MISSING_EMAIL', 'Email is required.');
  if (!code) return fieldError('MISSING_CODE', 'Confirmation code is required.');

  try {
    await apiPost<Record<string, never>>('/auth/confirm-sign-up', { email, code });
    return { ok: true, email };
  } catch (err) {
    return errorFrom(err);
  }
};

export const resendConfirmationAction = async (
  _prev: AuthActionResult,
  formData: FormData,
): Promise<AuthActionResult> => {
  const email = trim(formData.get('email'));

  if (!email) return fieldError('MISSING_EMAIL', 'Email is required.');

  try {
    await apiPost<Record<string, unknown>>('/auth/resend-confirmation', { email });
    return { ok: true, email };
  } catch (err) {
    return errorFrom(err);
  }
};

interface SignInResponseBody {
  authentication_result?: AuthTokens;
  challenge_name?: string;
}

export const signInAction = async (
  _prev: AuthActionResult,
  formData: FormData,
): Promise<AuthActionResult> => {
  const email = trim(formData.get('email'));
  const password = trim(formData.get('password'));
  const returnTo = trim(formData.get('return_to')) || '/';

  if (!email) return fieldError('MISSING_EMAIL', 'Email is required.');
  if (!password) return fieldError('MISSING_PASSWORD', 'Password is required.');

  let response: SignInResponseBody;
  try {
    response = await apiPost<SignInResponseBody>('/auth/sign-in', { email, password });
  } catch (err) {
    return errorFrom(err);
  }

  // MFA challenge — pool is configured for optional MFA but the UI doesn't
  // yet support the challenge → response flow. Until that ships, surface a
  // clear error rather than leaving the user stuck.
  if (response.challenge_name) {
    return fieldError(
      'MFA_NOT_SUPPORTED',
      "Multi-factor sign-in isn't supported yet. Contact support.",
    );
  }

  if (!response.authentication_result?.AccessToken) {
    return fieldError('UNEXPECTED_RESPONSE', 'Unexpected response from server.');
  }

  await createSession(response.authentication_result);
  // redirect throws NEXT_REDIRECT; Next.js's framework error boundary
  // catches it and navigates the browser. Must be outside the try/catch
  // above so we don't accidentally swallow it.
  redirect(returnTo);
};

export const forgotPasswordAction = async (
  _prev: AuthActionResult,
  formData: FormData,
): Promise<AuthActionResult> => {
  const email = trim(formData.get('email'));

  if (!email) return fieldError('MISSING_EMAIL', 'Email is required.');

  try {
    await apiPost<Record<string, unknown>>('/auth/forgot-password', { email });
    return { ok: true, email };
  } catch (err) {
    return errorFrom(err);
  }
};

export const resetPasswordAction = async (
  _prev: AuthActionResult,
  formData: FormData,
): Promise<AuthActionResult> => {
  const email = trim(formData.get('email'));
  const code = trim(formData.get('code'));
  const newPassword = trim(formData.get('new_password'));

  if (!email) return fieldError('MISSING_EMAIL', 'Email is required.');
  if (!code) return fieldError('MISSING_CODE', 'Confirmation code is required.');
  if (!newPassword) return fieldError('MISSING_PASSWORD', 'New password is required.');

  try {
    await apiPost<Record<string, never>>('/auth/reset-password', {
      email,
      code,
      new_password: newPassword,
    });
    return { ok: true };
  } catch (err) {
    return errorFrom(err);
  }
};

// Sign-out is invoked from a <form action={signOutAction}> without
// useActionState — it has no error path the user can do anything about,
// so we always clear cookies and redirect, even if the server-side revoke
// call fails. The unused FormData arg is needed because React's form
// action signature is (formData: FormData) => Promise<void>.
export const signOutAction = async (_formData?: FormData): Promise<void> => {
  const refreshToken = await getRefreshToken();

  if (refreshToken) {
    try {
      await apiPost<Record<string, never>>('/auth/sign-out', {
        refresh_token: refreshToken,
      });
    } catch {
      // Intentional: cookies still get cleared below. The Lambda's revoke
      // call is best-effort; a failed revoke doesn't block the user from
      // signing out client-side.
    }
  }

  await deleteSession();
  redirect('/');
};
