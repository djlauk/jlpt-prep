import { defineConfig, devices } from '@playwright/test';

// End-to-end tests against the real Go binary with a copy of the sample data
// in a temporary directory (e2e/global-setup.mjs). The frontend must be built
// first; `go tool task e2e` does that. Details: docs/developers.md.
export default defineConfig({
  testDir: 'e2e',
  globalSetup: './e2e/global-setup.mjs',
  // One server and one data directory: tests run one after another.
  workers: 1,
  fullyParallel: false,
  forbidOnly: true,
  reporter: [['list']],
  outputDir: 'test-results',
  use: {
    baseURL: 'http://127.0.0.1:4797',
    trace: 'retain-on-failure',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
});
