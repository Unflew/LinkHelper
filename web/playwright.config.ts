import { defineConfig } from '@playwright/test';

const existingServer = process.env.PLAYWRIGHT_BASE_URL;
export default defineConfig({
  testDir: './tests/e2e',
  use: { baseURL: existingServer || 'http://127.0.0.1:3100', browserName: 'chromium' },
  webServer: existingServer ? undefined : {
    command: 'pnpm exec next dev -H 127.0.0.1 -p 3100',
    url: 'http://127.0.0.1:3100',
    reuseExistingServer: true,
    timeout: 30000,
  },
});
