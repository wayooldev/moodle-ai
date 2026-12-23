import { test, expect } from "@playwright/test";

const canPreview = Boolean(
  process.env.VITE_CLERK_PUBLISHABLE_KEY || process.env.E2E_CLERK_PUBLISHABLE_KEY
);

test.describe("dashboard access", () => {
  test.skip(!canPreview, "Requires VITE_CLERK_PUBLISHABLE_KEY or E2E_CLERK_PUBLISHABLE_KEY");

  test("unauthenticated visitor is redirected away from dashboard", async ({
    page,
  }) => {
    await page.goto("/dashboard");
    await expect(page).not.toHaveURL(/\/dashboard$/);
  });
});
