import { defineConfig } from 'vite-plus'

export default defineConfig({
  fmt: {
    semi: false,
    singleQuote: true,
    printWidth: 100,
    tabWidth: 2,
    useTabs: false,
    trailingComma: 'all',
    endOfLine: 'lf',
    sortImports: false,
    sortPackageJson: false,
    ignorePatterns: [
      '**/dist/**',
      '**/node_modules/**',
      '**/*.md',
      '**/*.yml',
      '**/*.yaml',
      '**/*.toml',
      '**/*.toml.example',
      '**/*.jsonc',
      'apps/web/src/api/schema.d.ts',
      'apps/web/src/svg-component*.d.ts',
      'apps/server/static/**',
    ],
  },
  lint: {
    ignorePatterns: [
      '**/dist/**',
      '**/node_modules/**',
      'apps/web/src/api/schema.d.ts',
      'apps/web/src/svg-component*.d.ts',
    ],
    jsPlugins: [{ name: 'vite-plus', specifier: 'vite-plus/oxlint-plugin' }],
    rules: {
      'vite-plus/prefer-vite-plus-imports': 'error',
    },
    options: {
      typeAware: true,
      typeCheck: true,
    },
  },
})
