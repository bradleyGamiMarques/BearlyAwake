'use client';

import { AnimatePresence, useReducedMotion } from 'motion/react';
import * as m from 'motion/react-m';

import { AUTH_PASSWORD_RULES, type AuthPasswordRuleChecks } from '@/lib/auth-password-policy';

type AuthPasswordRequirementsProps = {
  checks: AuthPasswordRuleChecks;
};

const AuthPasswordRequirements = ({ checks }: AuthPasswordRequirementsProps) => {
  const shouldReduceMotion = useReducedMotion();
  // Spring overshoot signals "rule passed" without being shouty. Under
  // reduced-motion preference, the icon swap is instant — no spring, no fade.
  const iconTransition = shouldReduceMotion
    ? { duration: 0 }
    : ({ type: 'spring', visualDuration: 0.3, bounce: 0.45 } as const);

  return (
    <ul aria-label="Password requirements" className="space-y-1 text-sm">
      {AUTH_PASSWORD_RULES.map((rule) => {
        const ok = checks[rule.id] === true;
        return (
          <li key={rule.id} className="flex items-center gap-2">
            {/*
              popLayout pulls the exiting icon out of the row's flow so the
              entering icon doesn't push the label sideways during the swap.
              initial={false} suppresses the first-mount pop so the list
              doesn't fire five animations on page load — only state flips
              after that get the spring.
            */}
            <AnimatePresence mode="popLayout" initial={false}>
              <m.span
                key={ok ? 'valid' : 'invalid'}
                aria-hidden="true"
                initial={{ scale: 0, opacity: 0 }}
                animate={{ scale: 1, opacity: 1 }}
                exit={{ scale: 0, opacity: 0 }}
                transition={iconTransition}
                className={`block size-4 bg-current [mask-position:center] [mask-repeat:no-repeat] [mask-size:contain] ${
                  ok
                    ? "text-emerald-400 [mask-image:url('/check-circle.svg')]"
                    : "text-red-400 [mask-image:url('/x-circle.svg')]"
                }`}
              />
            </AnimatePresence>
            <span
              className={`transition-colors ${ok ? 'text-emerald-400' : 'text-foreground-secondary'}`}
            >
              <span className="sr-only">{ok ? 'Met: ' : 'Not met: '}</span>
              {rule.label}
            </span>
          </li>
        );
      })}
    </ul>
  );
};

export default AuthPasswordRequirements;
