import js from '@eslint/js';
import svelte from 'eslint-plugin-svelte';
import globals from 'globals';
import ts from 'typescript-eslint';
import svelteConfig from './svelte.config.js';

export default ts.config(
  { ignores: ['node_modules/', 'test-results/', 'playwright-report/'] },
  js.configs.recommended,
  ...ts.configs.strict,
  ...svelte.configs.recommended,
  {
    languageOptions: {
      globals: { ...globals.browser },
    },
  },
  {
    files: ['**/*.svelte', '**/*.svelte.ts'],
    languageOptions: {
      parserOptions: {
        parser: ts.parser,
        extraFileExtensions: ['.svelte'],
        svelteConfig,
      },
    },
  },
  {
    // Architecture rule: data access only through the repository layer.
    files: ['src/**/*.ts', 'src/**/*.svelte'],
    ignores: ['src/lib/repository/**'],
    rules: {
      'no-restricted-globals': [
        'error',
        { name: 'fetch', message: 'Use the repository layer (src/lib/repository).' },
        { name: 'XMLHttpRequest', message: 'Use the repository layer (src/lib/repository).' },
      ],
      'no-restricted-properties': [
        'error',
        { object: 'window', property: 'fetch', message: 'Use the repository layer.' },
        { object: 'globalThis', property: 'fetch', message: 'Use the repository layer.' },
      ],
    },
  },
  {
    files: ['*.config.ts', '*.config.js', 'e2e/**/*.mjs'],
    languageOptions: {
      globals: { ...globals.node },
    },
  },
);
