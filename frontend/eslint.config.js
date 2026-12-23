import js from '@eslint/js'
import reactHooks from 'eslint-plugin-react-hooks'
import { defineConfig, globalIgnores } from 'eslint/config'
import tseslint from 'typescript-eslint'

// Each layer may import only the layers listed for it. main.tsx wires them all.
const layers = ['domain', 'application', 'infrastructure', 'ui']
const allowed = {
  domain: [],
  application: ['domain'],
  infrastructure: ['domain', 'application'],
  ui: ['domain', 'application'],
}

const layerRules = layers.map((layer) => {
  const patterns = layers
    .filter((other) => other !== layer && !allowed[layer].includes(other))
    .map((other) => ({
      group: [`**/${other}/**`],
      message: `${layer} must not import ${other}.`,
    }))
  if (layer !== 'ui') {
    patterns.push({ group: ['react', 'react-dom', 'react/*', 'react-dom/*'], message: 'Only ui may import React.' })
  }
  return {
    files: [`src/${layer}/**/*.{ts,tsx}`],
    rules: { 'no-restricted-imports': ['error', { patterns }] },
  }
})

export default defineConfig([
  globalIgnores(['dist']),
  js.configs.recommended,
  tseslint.configs.recommended,
  reactHooks.configs.flat.recommended,
  ...layerRules,
])
