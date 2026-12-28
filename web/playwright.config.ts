import { defineConfig, devices } from '@playwright/test'
import { NOW } from './e2e/clock'

const PORT = 8090

// E2E tests run against the server in replay mode with the synthetic
// fixtures and a fixed clock (e2e/clock.ts), so they need no backend.
export default defineConfig({
  testDir: 'e2e',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [['list'], ['github'], ['html', { open: 'never' }]] : 'list',
  // Rendering can take seconds on a loaded machine, WebKit's above all.
  expect: { timeout: 15_000 },
  use: {
    baseURL: `http://127.0.0.1:${PORT}`,
    timezoneId: 'Europe/Helsinki',
    // The UI follows the browser's language.
    locale: 'en-US',
    trace: 'retain-on-failure',
  },
  projects: [
    { name: 'chromium', use: { ...devices['Desktop Chrome'] }, testIgnore: 'perf.spec.ts' },
    { name: 'webkit', use: { ...devices['Desktop Safari'] }, testIgnore: 'perf.spec.ts' },
    // Measures timing, so it runs alone after the others.
    {
      name: 'perf',
      use: { ...devices['Desktop Chrome'] },
      testMatch: 'perf.spec.ts',
      dependencies: ['chromium', 'webkit'],
    },
  ],
  webServer: {
    command: '../bin/mythtv-guide',
    url: `http://127.0.0.1:${PORT}/healthz`,
    env: {
      MODE: 'replay',
      FIXTURES_DIR: '../fixtures/synthetic',
      REPLAY_SHIFT: 'false',
      REPLAY_NOW: NOW,
      TZ: 'Europe/Helsinki',
      LISTEN_ADDR: `127.0.0.1:${PORT}`,
    },
  },
})
