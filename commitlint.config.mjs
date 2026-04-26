/**
 * Commitlint configuration.
 *
 * Enforces Conventional Commits:
 *   <type>[optional scope]: <description>
 *
 * Examples:
 *   feat(web): add article editor
 *   fix(api): handle request timeout
 *   chore(infra): add lefthook hooks
 */
export default {
  extends: ['@commitlint/config-conventional'],

  rules: {
    /**
     * Keep the subject readable in terminals, GitHub UI, and changelogs.
     */
    'header-max-length': [2, 'always', 70],

    /**
     * Require lower-case commit types like:
     *   feat, fix, chore
     */
    'type-case': [2, 'always', 'lower-case'],

    /**
     * Require the type to be one of the conventional project-approved types.
     */
    'type-enum': [
      2,
      'always',
      [
        'build',
        'chore',
        'ci',
        'docs',
        'feat',
        'fix',
        'perf',
        'refactor',
        'revert',
        'style',
        'test',
      ],
    ],

    /**
     * Keep scopes consistent when used.
     *
     * Valid:
     *   feat(web): add homepage
     *
     * Also valid:
     *   feat: add homepage
     */
    'scope-case': [2, 'always', 'lower-case'],

    /**
     * Conventional Commit subjects should not end with punctuation.
     */
    'subject-full-stop': [2, 'never', ['.', '!', '?']],

    /**
     * Prefer imperative mood:
     *   fix(api): handle timeout
     * instead of:
     *   fix(api): handled timeout
     */
    'subject-case': [
      2,
      'never',
      ['sentence-case', 'start-case', 'pascal-case', 'upper-case'],
    ],
  },
};
