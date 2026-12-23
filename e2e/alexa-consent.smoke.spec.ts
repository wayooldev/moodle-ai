import { clerk, clerkSetup } from "@clerk/testing/playwright";
import { test, expect } from "@playwright/test";

/**
 * Consent smoke for a signed-in user. Uses the Backend API sign-in helper so
 * headless runs do not depend on the password form or client-trust checks.
 */
const enabled =
  Boolean(process.env.E2E_CLERK_PUBLISHABLE_KEY) &&
  Boolean(process.env.E2E_CLERK_SECRET_KEY) &&
  Boolean(process.env.E2E_CLERK_USER_USERNAME);

test.describe("Alexa consent smoke", () => {
  test.skip(
    !enabled,
    "Requires E2E_CLERK_PUBLISHABLE_KEY, E2E_CLERK_SECRET_KEY and E2E_CLERK_USER_USERNAME"
  );

  test.beforeAll(async () => {
    process.env.CLERK_PUBLISHABLE_KEY = process.env.E2E_CLERK_PUBLISHABLE_KEY;
    process.env.CLERK_SECRET_KEY = process.env.E2E_CLERK_SECRET_KEY;
    await clerkSetup({
      publishableKey: process.env.E2E_CLERK_PUBLISHABLE_KEY!,
    });
  });

  test("consent page renders for signed-in user", async ({ page }) => {
    await page.goto("/");
    await clerk.signIn({
      page,
      emailAddress: process.env.E2E_CLERK_USER_USERNAME!,
    });
    await page.goto(
      "/oauth/alexa/consent?client_id=e2e-alexa&redirect_uri=https://example.com/cb&state=abc&code_challenge=challenge&code_challenge_method=S256&scope=mcp:tools"
    );
    await expect(page.getByRole("heading", { name: /Vincular asistente de voz/i })).toBeVisible({
      timeout: 15_000,
    });
    await expect(
      page.getByRole("button", { name: /Aprobar y continuar/i })
    ).toBeVisible();
  });
});
