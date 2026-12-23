import { defineConfig, devices } from "@playwright/test";

const previewKey =
  process.env.VITE_CLERK_PUBLISHABLE_KEY ||
  process.env.E2E_CLERK_PUBLISHABLE_KEY ||
  "";

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? "github" : "list",
  use: {
    baseURL: process.env.E2E_BASE_URL || "http://127.0.0.1:4174",
    trace: "on-first-retry",
  },
  projects: [
    {
      name: "chromium",
      use: { ...devices["Desktop Chrome"] },
    },
  ],
  webServer: previewKey
    ? {
        command: "bun run --cwd apps/web preview -- --host 127.0.0.1 --port 4174 --strictPort",
        url: "http://127.0.0.1:4174",
        reuseExistingServer: !process.env.CI,
        env: {
          ...process.env,
          VITE_CLERK_PUBLISHABLE_KEY: previewKey,
        },
      }
    : undefined,
});
