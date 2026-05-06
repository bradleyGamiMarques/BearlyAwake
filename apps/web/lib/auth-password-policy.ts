// Mirror of the Cognito user pool password policy.
// Keep in sync with environments/sandbox/cognito.tf:49-57 — if the policy
// there changes, update this list and the symbol set below.

export type AuthPasswordRule = {
  id: string;
  label: string;
  test: (password: string) => boolean;
};

// Cognito's symbol set, per
// https://docs.aws.amazon.com/cognito/latest/developerguide/user-pool-settings-policies.html
const SYMBOL_PATTERN = /[\^$*.[\]{}()?\-"!@#%&/\\,><':;|_~`+=]/;

// `as const satisfies` keeps each rule's id as a literal type so we can
// derive AuthPasswordRuleId below and offer a typed lookup helper.
export const AUTH_PASSWORD_RULES = [
  { id: 'length', label: 'At least 8 characters', test: (p: string) => p.length >= 8 },
  { id: 'lowercase', label: 'One lowercase letter', test: (p: string) => /[a-z]/.test(p) },
  { id: 'uppercase', label: 'One uppercase letter', test: (p: string) => /[A-Z]/.test(p) },
  { id: 'number', label: 'One number', test: (p: string) => /[0-9]/.test(p) },
  { id: 'symbol', label: 'One symbol', test: (p: string) => SYMBOL_PATTERN.test(p) },
] as const satisfies readonly AuthPasswordRule[];

export type AuthPasswordRuleId = (typeof AUTH_PASSWORD_RULES)[number]['id'];

export type AuthPasswordRuleChecks = Partial<Record<AuthPasswordRuleId, boolean>>;

// Look up a single rule by its id. The throw is a runtime safety net — the
// AuthPasswordRuleId type prevents typo'd ids at call sites, but defending
// at runtime gives a clear failure if AUTH_PASSWORD_RULES is ever edited
// inconsistently with the type.
export const findAuthPasswordRule = (id: AuthPasswordRuleId): AuthPasswordRule => {
  const rule = AUTH_PASSWORD_RULES.find((r) => r.id === id);
  if (!rule) throw new Error(`AUTH_PASSWORD_RULES missing rule "${id}"`);
  return rule;
};

// Evaluate the password against the rules the caller cares about. Sign-up
// passes every rule id; sign-in only passes ['length']. Caller-driven so
// each view's intent is explicit at the call site instead of every view
// implicitly running every rule.
//
// Callers pass the password transiently (straight from a change event) so
// it never has to live in component state — only the per-rule booleans do.
export const evaluateAuthPasswordRuleChecks = (
  password: string,
  ids: readonly AuthPasswordRuleId[],
): AuthPasswordRuleChecks => {
  const checks: AuthPasswordRuleChecks = {};
  for (const id of ids) {
    checks[id] = findAuthPasswordRule(id).test(password);
  }
  return checks;
};

export const allAuthPasswordRuleChecksPassed = (
  checks: AuthPasswordRuleChecks,
  ids: readonly AuthPasswordRuleId[],
): boolean => ids.every((id) => checks[id] === true);
