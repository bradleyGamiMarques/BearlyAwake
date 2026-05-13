import stylistic from '@stylistic/eslint-plugin';
import nextVitals from 'eslint-config-next/core-web-vitals';
import nextTs from 'eslint-config-next/typescript';
import betterTailwindcss from 'eslint-plugin-better-tailwindcss';
import checkFile from 'eslint-plugin-check-file';
import importX from 'eslint-plugin-import-x';
import unusedImports from 'eslint-plugin-unused-imports';
import { defineConfig, globalIgnores } from 'eslint/config';

const eslintConfig = defineConfig([
  ...nextVitals,
  ...nextTs,

  {
    files: ['**/*.{js,jsx,ts,tsx}'],

    plugins: {
      '@stylistic': stylistic,
      'import-x': importX,
      'unused-imports': unusedImports,
      'better-tailwindcss': betterTailwindcss,
      'check-file': checkFile,
    },

    settings: {
      'better-tailwindcss': {
        entryPoint: 'app/globals.css',
      },
    },

    rules: {
      // File naming conventions
      // Component files must end with .component.tsx
      // The name before .component.tsx must be kebab-case
      'check-file/filename-naming-convention': [
        'error',
        {
          'components/**/*.component.tsx': 'KEBAB_CASE',
        },
        {
          ignoreMiddleExtensions: true,
        },
      ],

      'check-file/filename-blocklist': [
        'error',
        {
          'components/**/!(*.component).tsx': '*.component.tsx',
        },
      ],
      // Tailwind
      'better-tailwindcss/no-conflicting-classes': 'error',
      'better-tailwindcss/no-duplicate-classes': 'error',

      // Require semicolons
      '@stylistic/semi': ['error', 'always'],
      'no-unused-vars': 'off',
      '@next/next/no-html-link-for-pages': 'off',
      '@typescript-eslint/no-unused-vars': [
        'error',
        {
          vars: 'all',
          varsIgnorePattern: '^(_|[A-Z_])',
          args: 'after-used',
          argsIgnorePattern: '^_',
        },
      ],
      'unused-imports/no-unused-imports': 'error',

      // Some useful import-x rules
      'import-x/no-self-import': 'error',
      'import-x/no-cycle': ['warn', { maxDepth: 1 }],
      'import-x/newline-after-import': 'error',
      'import-x/no-duplicates': 'error',

      // ----- Extra a11y on top of Next defaults -----
      'jsx-a11y/alt-text': 'warn',
      'jsx-a11y/anchor-is-valid': 'warn',
      'jsx-a11y/aria-role': 'warn',
      'jsx-a11y/no-autofocus': 'warn',
    },
  },
  // Override default ignores of eslint-config-next.
  globalIgnores([
    // Default ignores of eslint-config-next:
    '.next/**',
    'out/**',
    'build/**',
    'next-env.d.ts',
  ]),
]);

export default eslintConfig;
