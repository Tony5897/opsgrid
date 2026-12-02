import { defineConfig, devices } from "@playwright/test";

/**
 * E2E runs against the production-like stack: the Go API serving the embedded
 * SPA (`make dev` → http://localhost:8080). Override with E2E_BASE_URL.
 */
export default defineConfig({
  testDir: "./e2e",
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [["github"], ["html", { open: "never" }]] : [["list"]],
  use: {
    baseURL: process.env.E2E_BASE_URL ?? "http://localhost:8080",
    trace: "retain-on-failure",
    video: "retain-on-failure",
    screenshot: "only-on-failure",
  },
  projects: [
    // Signs the seeded dispatcher in once; authenticated specs reuse the session.
    { name: "setup", testMatch: /.*\.setup\.ts/ },
    { name: "desktop-chromium", use: { ...devices["Desktop Chrome"] }, dependencies: ["setup"] },
    { name: "mobile-chromium", use: { ...devices["Pixel 7"] }, dependencies: ["setup"] },
  ],
});
