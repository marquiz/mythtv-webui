/// <reference types="vitest/config" />
import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [svelte()],
  build: {
    // Embedded into the Go binary by embed.go.
    outDir: 'dist/spa',
    emptyOutDir: true,
  },
  test: {
    // Playwright tests live in e2e/.
    include: ['src/**/*.test.ts'],
  },
  server: {
    // The Go server, run by `make dev`. It compares Origin with Host to refuse
    // writes from other sites, so the browser's Host is kept.
    proxy: {
      '/api': { target: 'http://localhost:8080', changeOrigin: false },
      '/auth': { target: 'http://localhost:8080', changeOrigin: false },
    },
  },
})
