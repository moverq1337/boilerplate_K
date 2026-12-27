import js from "@eslint/js";
import globals from "globals";
import reactHooks from "eslint-plugin-react-hooks";
import reactRefresh from "eslint-plugin-react-refresh";
import tseslint from "typescript-eslint";

const fsdLayerRule = (forbiddenLayers) => ({
  "no-restricted-imports": [
    "error",
    {
      patterns: forbiddenLayers.map((layer) => ({
        group: [`@/${layer}`, `@/${layer}/*`],
        message: `FSD violation: cannot import from upper layer "${layer}".`,
      })),
    },
  ],
});

export default tseslint.config(
  { ignores: ["dist", "node_modules"] },
  {
    extends: [js.configs.recommended, ...tseslint.configs.recommended],
    files: ["**/*.{ts,tsx}"],
    languageOptions: {
      ecmaVersion: 2022,
      globals: globals.browser,
    },
    plugins: {
      "react-hooks": reactHooks,
      "react-refresh": reactRefresh,
    },
    rules: {
      ...reactHooks.configs.recommended.rules,
      "react-refresh/only-export-components": ["warn", { allowConstantExport: true }],
    },
  },
  // Feature-Sliced Design layer boundary enforcement
  {
    files: ["src/shared/**/*.{ts,tsx}"],
    rules: fsdLayerRule(["entities", "features", "widgets", "pages", "app"]),
  },
  {
    files: ["src/entities/**/*.{ts,tsx}"],
    rules: fsdLayerRule(["features", "widgets", "pages", "app"]),
  },
  {
    files: ["src/features/**/*.{ts,tsx}"],
    rules: fsdLayerRule(["widgets", "pages", "app"]),
  },
  {
    files: ["src/widgets/**/*.{ts,tsx}"],
    rules: fsdLayerRule(["pages", "app"]),
  },
  {
    files: ["src/pages/**/*.{ts,tsx}"],
    rules: fsdLayerRule(["app"]),
  }
);
