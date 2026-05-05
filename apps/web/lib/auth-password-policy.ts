// Mirror of the Cognito user pool password policy.
// Keep in sync with environments/sandbox/cognito.tf:49-57 — if the policy
// there changes, update this list and the symbol set below.

export type AuthPasswordRule = {
  id: string;
  label: string;
  test: (password: string) => boolean;
};

export type AuthPasswordRuleChecks = Record<string, boolean>;

// Cognito's symbol set, per
// https://docs.aws.amazon.com/cognito/latest/developerguide/user-pool-settings-policies.html
const SYMBOL_PATTERN = /[\^$*.[\]{}()?\-"!@#%&/\\,><':;|_~`+=]/;

export const AUTH_PASSWORD_RULES: readonly AuthPasswordRule[] = [
  { id: 'length', label: 'At least 8 characters', test: (p) => p.length >= 8 },
  { id: 'lowercase', label: 'One lowercase letter', test: (p) => /[a-z]/.test(p) },
  { id: 'uppercase', label: 'One uppercase letter', test: (p) => /[A-Z]/.test(p) },
  { id: 'number', label: 'One number', test: (p) => /[0-9]/.test(p) },
  { id: 'symbol', label: 'One symbol', test: (p) => SYMBOL_PATTERN.test(p) },
];

// Evaluate the password against every rule and return only the boolean
// results. Callers pass the password in transiently (e.g. straight from a
// change event) so it never has to live in component state — only the
// per-rule booleans do.
export const evaluateAuthPasswordRuleChecks = (password: string): AuthPasswordRuleChecks =>
  Object.fromEntries(AUTH_PASSWORD_RULES.map((rule) => [rule.id, rule.test(password)]));

export const allAuthPasswordRuleChecksPassed = (checks: AuthPasswordRuleChecks): boolean =>
  AUTH_PASSWORD_RULES.every((rule) => checks[rule.id] === true);
