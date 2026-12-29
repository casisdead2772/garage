import next from 'eslint-config-next';

const eslintConfig = [
  ...next,
  {
    rules: {
      'no-restricted-imports': ['error', {
        patterns: [{ regex: '^\\.\\./', message: 'Use the @/ alias instead of parent-relative imports.' }],
      }],
    },
  },
  {
    ignores: ['.next/**', 'node_modules/**', 'out/**', 'next-env.d.ts'],
  },
];

export default eslintConfig;
