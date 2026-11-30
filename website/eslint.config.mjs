import pluginJs from '@eslint/js';
import pluginNext from '@next/eslint-plugin-next';
import pluginReact from 'eslint-plugin-react';
import globals from 'globals';

export default [
    { files: ['src/**/*.{js,mjs,cjs,jsx}'] },
    { ignores: ['.next/**/*', 'out/**/*', 'src/components/shadcn/**/*', 'src/hooks/use-mobile.js'] },
    pluginJs.configs.recommended,
    pluginReact.configs.flat.recommended,
    pluginNext.configs.recommended,
    {
        rules: {
            'quotes': ['error', 'single'],
            'react/react-in-jsx-scope': 'off',
            'react/prop-types': 'off',
            'semi': 'error',
            'require-await': 'error',
            'prefer-const': 'error',
            'no-var': 'error',
            'no-unused-expressions': 'error',
            'no-unneeded-ternary': 'error',
            'no-undef-init': 'error',
            'no-new-wrappers': 'error',
            '@next/next/no-img-element': 'off'
        },
        languageOptions: {
            globals: {
                ...globals.node,
                ...globals.browser
            }
        },
        settings: {
            react: {
                version: 'detect'
            }
        }
    }
];