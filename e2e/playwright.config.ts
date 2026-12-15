import { defineConfig } from "@playwright/test";

const baseURL = process.env.BASE_URL ?? "http://localhost";

export default defineConfig({
  testDir: "tests",
  timeout: 30_000,
  retries: process.env.CI ? 1 : 0,
  reporter: [["list"], ["html", { open: "never" }]],
  use: {
    baseURL,
    trace: "retain-on-failure",
    storageState: process.env.SMOKE_SID
      ? {
          cookies: [{
            name: "alpham_sid", value: process.env.SMOKE_SID, domain: new URL(baseURL).hostname, path: "/",
            httpOnly: true, secure: baseURL.startsWith("https"), sameSite: "Lax", expires: -1,
          }],
          origins: [],
        }
      : undefined,
  },
  projects: [{ name: "chromium", use: { browserName: "chromium" } }],
});
