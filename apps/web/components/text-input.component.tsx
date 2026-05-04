'use client';

import type { InputHTMLAttributes } from 'react';
import { useId, useState } from 'react';
import * as m from 'motion/react-m';

type TextInputProps = {
  label: string;
  error?: string;
} & Omit<InputHTMLAttributes<HTMLInputElement>, 'placeholder' | 'size'>;

const EyeIcon = () => (
  <svg
    xmlns="http://www.w3.org/2000/svg"
    width="20"
    height="20"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    strokeWidth="2"
    strokeLinecap="round"
    strokeLinejoin="round"
    aria-hidden="true"
  >
    <path d="M2 12s3-7 10-7 10 7 10 7-3 7-10 7-10-7-10-7Z" />
    <circle cx="12" cy="12" r="3" />
  </svg>
);

const EyeOffIcon = () => (
  <svg
    xmlns="http://www.w3.org/2000/svg"
    width="20"
    height="20"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    strokeWidth="2"
    strokeLinecap="round"
    strokeLinejoin="round"
    aria-hidden="true"
  >
    <path d="m9.88 9.88a3 3 0 1 0 4.24 4.24" />
    <path d="M10.73 5.08A10.43 10.43 0 0 1 12 5c7 0 10 7 10 7a13.16 13.16 0 0 1-1.67 2.68" />
    <path d="M6.61 6.61A13.526 13.526 0 0 0 2 12s3 7 10 7a9.74 9.74 0 0 0 5.39-1.61" />
    <line x1="2" y1="2" x2="22" y2="22" />
  </svg>
);

const TextInput = ({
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
}: TextInputProps) => {
  const generatedId = useId();
  const inputId = id ?? generatedId;
  const errorId = error ? `${inputId}-error` : undefined;

  const [focused, setFocused] = useState(false);
  const [hasValue, setHasValue] = useState(Boolean(value ?? defaultValue));
  const [showPassword, setShowPassword] = useState(false);
  const isFloating = focused || hasValue;
  const isPassword = type === 'password';
  const effectiveType = isPassword && showPassword ? 'text' : type;

  return (
    <div className={`font-input relative ${className}`}>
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
        className={`text-foreground block w-full rounded-lg bg-white/5 px-4 pt-5 pb-2 ring-1 transition focus-visible:ring-2 focus-visible:outline-none ${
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
            {showPassword ? <EyeOffIcon /> : <EyeIcon />}
          </button>
          <span
            aria-hidden="true"
            className="pointer-events-none absolute right-0 bottom-full z-10 mb-1 rounded bg-black/80 px-2 py-1 text-xs whitespace-nowrap text-white opacity-0 transition-opacity group-hover:opacity-100 group-focus-within:opacity-100"
          >
            {showPassword ? 'Hide password' : 'Reveal password'}
          </span>
        </div>
      ) : null}
      {error ? (
        <p id={errorId} role="alert" className="mt-1 text-sm text-red-400">
          {error}
        </p>
      ) : null}
    </div>
  );
};

export default TextInput;
