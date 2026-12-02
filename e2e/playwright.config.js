// E2E contra la web desplegada en staging. by FR · FRPROGRAMITY
const { defineConfig } = require('@playwright/test');
module.exports = defineConfig({
  testDir: './tests',
  timeout: 60000,
  retries: 1,
  use: { baseURL: process.env.STAGING_URL || 'http://localhost:8081', trace: 'retain-on-failure' },
});
