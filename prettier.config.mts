import { type Config } from 'prettier';

const config: Config = {
  trailingComma: 'all',
  singleQuote: true,
  plugins: [
    '@ianvs/prettier-plugin-sort-imports',
    'prettier-plugin-tailwindcss',
  ],
  importOrder: ['^react$', '<THIRD_PARTY_MODULES>', '', '^[./]'],

  // Let the plugin fully understand TS/JSX files
  importOrderParserPlugins: ['jsx', 'typescript'],
};

export default config;
