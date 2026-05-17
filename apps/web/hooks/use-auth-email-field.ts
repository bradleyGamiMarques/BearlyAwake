'use client';

import type { ChangeEvent, FocusEvent } from 'react';
import { useState } from 'react';

import { isAuthEmailValid } from '@/lib/auth-email-policy';

export type UseAuthEmailField = {
  emailValid: boolean;
  emailFieldProps: {
    error: string | undefined;
    onChange: (event: ChangeEvent<HTMLInputElement>) => void;
    onBlur: (event: FocusEvent<HTMLInputElement>) => void;
  };
  // Resets the derived flags to match an empty/freshly-mounted input.
  // Call from the parent form's onReset so React 19's auto-form-reset
  // doesn't leave emailValid=true sitting over an empty email field.
  resetEmail: () => void;
};

// Encapsulates the live email-validation pattern used across every auth view
// that takes an email. Tracks only the validity flag (for button gating) and
// a "show error?" flag (for the inline message + red ring) — the email value
// itself stays in the DOM input and goes straight from FormData to the
// Server Action without being copied into React state.
//
// The inline error appears on blur if the field has content but doesn't
// parse, and clears as soon as the user types something valid so they get
// instant positive feedback while fixing it.
export const useAuthEmailField = (): UseAuthEmailField => {
  const [emailValid, setEmailValid] = useState(false);
  const [emailHasFormatError, setEmailHasFormatError] = useState(false);

  return {
    emailValid,
    emailFieldProps: {
      error: emailHasFormatError ? 'Enter a valid email address.' : undefined,
      onChange: (event) => {
        const value = event.target.value;
        const valid = isAuthEmailValid(value);
        setEmailValid(valid);
        if (valid) setEmailHasFormatError(false);
      },
      onBlur: (event) => {
        const value = event.target.value;
        setEmailHasFormatError(value.length > 0 && !isAuthEmailValid(value));
      },
    },
    resetEmail: () => {
      setEmailValid(false);
      setEmailHasFormatError(false);
    },
  };
};
