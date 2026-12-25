import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [svelte()],
  build: {
    // Embedded into the Go binary by embed.go.
    outDir: 'dist/spa',
    emptyOutDir: true,
  },
  server: {
    // The Go server, run by `make dev`.
    proxy: { '/api': 'http://localhost:8080' },
  },
})
