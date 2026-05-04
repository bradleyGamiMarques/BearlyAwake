'use client';

import type { InputHTMLAttributes } from 'react';
import { useId, useState } from 'react';
import * as m from 'motion/react-m';

type TextInputProps = {
  label: string;
  error?: string;
} & Omit<InputHTMLAttributes<HTMLInputElement>, 'placeholder' | 'size'>;

const TextInput = ({
  label,
  error,
  id,
  className = '',
  defaultValue,
  value,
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
  const isFloating = focused || hasValue;

  return (
    <div className={`font-input relative ${className}`}>
      <input
        {...inputProps}
        id={inputId}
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
          error
            ? 'ring-red-400 focus-visible:ring-red-400'
            : 'ring-white/15 focus-visible:ring-white/40'
        }`}
      />
      <m.label
        htmlFor={inputId}
        animate={{
          y: isFloating ? 0 : 14,
          scale: isFloating ? 0.75 : 1,
        }}
        transition={{ duration: 0.15, ease: 'easeOut' }}
        className="text-foreground-secondary pointer-events-none absolute top-1.5 left-4 origin-top-left"
      >
        {label}
      </m.label>
      {error ? (
        <p id={errorId} role="alert" className="mt-1 text-sm text-red-400">
          {error}
        </p>
      ) : null}
    </div>
  );
};

export default TextInput;
