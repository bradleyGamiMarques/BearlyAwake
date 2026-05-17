'use client';

import {
  useEffect,
  useId,
  useRef,
  useState,
  type ChangeEvent,
  type ClipboardEvent,
  type FocusEvent,
  type KeyboardEvent,
} from 'react';
import * as m from 'motion/react-m';

type AuthPanelOtpInputProps = {
  name: string;
  length?: number;
  focusOnMount?: boolean;
  error?: string;
  // Exposes only completeness, not the code value — confirmation codes are
  // sensitive auth secrets and should stay contained to this component (and
  // the form's FormData on submit). Parents gate submit on the boolean.
  onValidityChange?: (complete: boolean) => void;
  onComplete?: (code: string) => void;
};

const AuthPanelOtpInput = ({
  name,
  length = 6,
  focusOnMount = false,
  error,
  onValidityChange,
  onComplete,
}: AuthPanelOtpInputProps) => {
  const groupId = useId();
  const errorId = error ? `${groupId}-error` : undefined;
  const [digits, setDigits] = useState<string[]>(() =>
    Array<string>(length).fill(''),
  );
  const inputRefs = useRef<Array<HTMLInputElement | null>>([]);
  const containerRef = useRef<HTMLDivElement>(null);

  // React 19 auto-resets the parent <form> after its action completes, but
  // only touches uncontrolled inputs. The digit boxes are fully controlled
  // by `digits` state, so without this they'd stay populated across a
  // Lambda error — visible code over an empty hidden input is worse than
  // making the user re-paste. Listen for the form's 'reset' event so the
  // OTP self-heals without making the parent coordinate.
  useEffect(() => {
    const form = containerRef.current?.closest('form');
    if (!form) return;
    const handleReset = () => {
      setDigits(Array<string>(length).fill(''));
      onValidityChange?.(false);
    };
    form.addEventListener('reset', handleReset);
    return () => form.removeEventListener('reset', handleReset);
  }, [length, onValidityChange]);

  const focusInput = (index: number) => {
    const clamped = Math.max(0, Math.min(length - 1, index));
    const target = inputRefs.current[clamped];
    target?.focus();
    target?.select();
  };

  const commit = (next: string[]) => {
    setDigits(next);
    const isComplete = next.every((d) => d !== '');
    onValidityChange?.(isComplete);
    if (isComplete) onComplete?.(next.join(''));
  };

  const distribute = (text: string, startIndex: number) => {
    const onlyDigits = text.replace(/\D/g, '').slice(0, length - startIndex);
    if (!onlyDigits) return;
    const next = [...digits];
    for (let i = 0; i < onlyDigits.length; i++) {
      next[startIndex + i] = onlyDigits[i] ?? '';
    }
    commit(next);
    focusInput(startIndex + onlyDigits.length);
  };

  const handleChange =
    (index: number) => (event: ChangeEvent<HTMLInputElement>) => {
      const onlyDigits = event.target.value.replace(/\D/g, '');

      if (onlyDigits.length > 1) {
        distribute(onlyDigits, index);
        return;
      }

      const next = [...digits];
      next[index] = onlyDigits;
      commit(next);
      if (onlyDigits && index < length - 1) focusInput(index + 1);
    };

  const handleKeyDown =
    (index: number) => (event: KeyboardEvent<HTMLInputElement>) => {
      if (event.key === 'Backspace' && !digits[index] && index > 0) {
        event.preventDefault();
        const next = [...digits];
        next[index - 1] = '';
        commit(next);
        focusInput(index - 1);
      } else if (event.key === 'ArrowLeft' && index > 0) {
        event.preventDefault();
        focusInput(index - 1);
      } else if (event.key === 'ArrowRight' && index < length - 1) {
        event.preventDefault();
        focusInput(index + 1);
      }
    };

  const handlePaste =
    (index: number) => (event: ClipboardEvent<HTMLInputElement>) => {
      event.preventDefault();
      distribute(event.clipboardData.getData('text'), index);
    };

  const handleFocus = (event: FocusEvent<HTMLInputElement>) => {
    event.target.select();
  };

  return (
    <div ref={containerRef} className="font-input">
      <div
        role="group"
        aria-label="Verification code"
        aria-describedby={errorId}
        className="flex w-full justify-between"
      >
        {Array.from({ length }, (_, index) => (
          <input
            key={index}
            ref={(el) => {
              inputRefs.current[index] = el;
            }}
            type="text"
            inputMode="numeric"
            autoComplete={index === 0 ? 'one-time-code' : 'off'}
            aria-label={`Digit ${index + 1}`}
            value={digits[index] ?? ''}
            onChange={handleChange(index)}
            onKeyDown={handleKeyDown(index)}
            onPaste={handlePaste(index)}
            onFocus={handleFocus}
            // eslint-disable-next-line jsx-a11y/no-autofocus
            autoFocus={focusOnMount && index === 0}
            className={`text-foreground h-12 w-10 rounded-lg bg-white/5 text-center text-xl font-semibold ring-1 transition focus-visible:ring-2 focus-visible:outline-none sm:h-14 sm:w-12 sm:text-2xl ${
              error
                ? 'ring-red-400 focus-visible:ring-red-400'
                : 'ring-white/15 focus-visible:ring-white/40'
            }`}
          />
        ))}
      </div>
      <input type="hidden" name={name} value={digits.join('')} />
      {error ? (
        <m.p
          id={errorId}
          role="alert"
          initial={{ opacity: 0, y: -4 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.2, ease: 'easeOut' }}
          className="mt-1 text-sm text-red-400"
        >
          {error}
        </m.p>
      ) : null}
    </div>
  );
};

export default AuthPanelOtpInput;
