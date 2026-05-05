'use client';

import { AUTH_PASSWORD_RULES, type AuthPasswordRuleChecks } from '@/lib/auth-password-policy';

type AuthPasswordRequirementsProps = {
  checks: AuthPasswordRuleChecks;
};

const AuthPasswordRequirements = ({ checks }: AuthPasswordRequirementsProps) => (
  <ul aria-label="Password requirements" className="space-y-1 text-sm">
    {AUTH_PASSWORD_RULES.map((rule) => {
      const ok = checks[rule.id] === true;
      return (
        <li key={rule.id} className="flex items-center gap-2">
          <span
            aria-hidden="true"
            className={`block size-4 bg-current transition-colors [mask-position:center] [mask-repeat:no-repeat] [mask-size:contain] ${
              ok
                ? "text-emerald-400 [mask-image:url('/check-circle.svg')]"
                : "text-red-400 [mask-image:url('/x-circle.svg')]"
            }`}
          />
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

export default AuthPasswordRequirements;
