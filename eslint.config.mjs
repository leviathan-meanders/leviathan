export const LEVIATHAN_GEOMETRY_RULES = Object.freeze({
  'max-len': [
    'error',
    {
      code: 80,
      tabWidth: 2,
      ignoreUrls: false,
      ignoreStrings: false,
      ignoreTemplateLiterals: false,
      ignoreRegExpLiterals: false,
    },
  ],
  'max-lines': [
    'error',
    {
      max: 400,
      skipBlankLines: false,
      skipComments: false,
    },
  ],
  'max-lines-per-function': [
    'error',
    {
      max: 60,
      skipBlankLines: false,
      skipComments: false,
      IIFEs: true,
    },
  ],
  complexity: ['error', 10],
  'max-depth': ['error', 3],
  'no-console': 'error',
  'no-eval': 'error',
  'no-implied-eval': 'error',
  'no-var': 'error',
  'prefer-const': 'error',
  eqeqeq: ['error', 'always'],
});

export const LEVIATHAN_TS_STRICT_RULES = Object.freeze({
  '@typescript-eslint/no-explicit-any': 'error',
  '@typescript-eslint/no-non-null-assertion': 'error',
  '@typescript-eslint/consistent-type-assertions': [
    'error',
    { assertionStyle: 'never' },
  ],
  '@typescript-eslint/explicit-function-return-type': 'error',
  '@typescript-eslint/no-floating-promises': 'error',
  '@typescript-eslint/no-misused-promises': 'error',
  '@typescript-eslint/strict-boolean-expressions': 'error',
});

export default [
  {
    ignores: [
      '.cache/**',
      'dist/**',
      'out/**',
      'coverage/**',
      'node_modules/**',
      'runtime/**',
    ],
  },
  {
    files: ['**/*.{js,mjs,cjs}'],
    rules: LEVIATHAN_GEOMETRY_RULES,
  },
];
