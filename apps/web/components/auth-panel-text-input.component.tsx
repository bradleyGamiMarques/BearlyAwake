'use client';

import type { InputHTMLAttributes } from 'react';
import { useEffect, useId, useRef, useState } from 'react';
import * as m from 'motion/react-m';

type AuthPanelTextInputProps = {
  label: string;
  error?: string;
} & Omit<InputHTMLAttributes<HTMLInputElement>, 'placeholder' | 'size'>;

const AuthPanelTextInput = ({
  label,
  error,
  id,
  className = '',
  defaultValue,
  value,
  type,
  onFocus,
  onBlur,
  onChange,
  ...inputProps
}: AuthPanelTextInputProps) => {
  const generatedId = useId();
  const inputId = id ?? generatedId;
  const errorId = error ? `${inputId}-error` : undefined;

  const [focused, setFocused] = useState(false);
  const [hasValue, setHasValue] = useState(Boolean(value ?? defaultValue));
  const [showPassword, setShowPassword] = useState(false);
  const isFloating = focused || hasValue;
  const isPassword = type === 'password';
  const effectiveType = isPassword && showPassword ? 'text' : type;
  const wrapperRef = useRef<HTMLDivElement>(null);

  // React 19 auto-resets the parent <form> after its action completes, but
  // form.reset() doesn't fire onChange — so hasValue stays stuck at whatever
  // the user last typed, leaving the floating label hovering above an empty
  // input. Hook into the form's 'reset' event so hasValue tracks the value
  // the input is about to be reset to (defaultValue, or empty).
  useEffect(() => {
    const form = wrapperRef.current?.closest('form');
    if (!form) return;
    const handleReset = () => {
      setHasValue(Boolean(value ?? defaultValue));
    };
    form.addEventListener('reset', handleReset);
    return () => form.removeEventListener('reset', handleReset);
  }, [value, defaultValue]);

  return (
    <div ref={wrapperRef} className={`font-input relative ${className}`}>
      <input
        {...inputProps}
        id={inputId}
        type={effectiveType}
        value={value}
        defaultValue={defaultValue}
        aria-invalid={error ? true : undefined}
        aria-describedby={errorId}
        onFocus={(event) => {
          setFocused(true);
          onFocus?.(event);
        }}
        onBlur={(event) => {
          setFocused(false);
          onBlur?.(event);
        }}
        onChange={(event) => {
          setHasValue(event.target.value.length > 0);
          onChange?.(event);
        }}
        className={`text-foreground block w-full rounded-lg bg-white/5 px-4 pt-5 pb-3 ring-1 transition focus-visible:ring-2 focus-visible:outline-none ${
          isPassword ? 'pr-12' : ''
        } ${
          error
            ? 'ring-red-400 focus-visible:ring-red-400'
            : 'ring-white/15 focus-visible:ring-white/40'
        }`}
      />
      <m.label
        htmlFor={inputId}
        initial={false}
        animate={{
          y: isFloating ? 0 : 14,
          scale: isFloating ? 0.75 : 1,
        }}
        transition={{ duration: 0.15, ease: 'easeOut' }}
        className="text-foreground-secondary pointer-events-none absolute top-1.5 left-4 origin-top-left"
      >
        {label}
      </m.label>
      {isPassword ? (
        <div className="group absolute top-1/2 right-2 -translate-y-1/2">
          <button
            type="button"
            onClick={() => setShowPassword((prev) => !prev)}
            aria-label={showPassword ? 'Hide password' : 'Reveal password'}
            aria-pressed={showPassword}
            aria-controls={inputId}
            className="text-foreground-secondary hover:text-foreground block rounded p-2 transition hover:cursor-pointer focus-visible:ring-2 focus-visible:ring-white/40 focus-visible:outline-none"
          >
            <span
              aria-hidden="true"
              className={`block h-5 w-5 bg-current [mask-position:center] [mask-repeat:no-repeat] [mask-size:contain] ${
                showPassword
                  ? "[mask-image:url('/eye-off.svg')]"
                  : "[mask-image:url('/eye.svg')]"
              }`}
            />
          </button>
          <span
            aria-hidden="true"
            className="pointer-events-none absolute right-0 bottom-full z-10 mb-1 rounded bg-black/80 px-2 py-1 text-xs whitespace-nowrap text-white opacity-0 transition-opacity group-focus-within:opacity-100 group-hover:opacity-100"
          >
            {showPassword ? 'Hide password' : 'Reveal password'}
          </span>
        </div>
      ) : null}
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

export default AuthPanelTextInput;
