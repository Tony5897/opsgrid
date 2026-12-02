import { expect, test as setup } from "@playwright/test";
import { DANA_STATE } from "./auth-state";

// One real Keycloak sign-in per run. Signing the same user in from several
// workers at once trips Keycloak's brute-force "quick login" check, which then
// rejects valid credentials for a minute.
setup("sign in as dana", async ({ page }) => {
  setup.setTimeout(90_000);
  await page.goto("/auth/login?returnTo=/");
  await page.waitForURL(/realms\/opsgrid/, { timeout: 30_000 });
  const user = page.locator("#username, input[name=username]").first();
  const pass = page.locator("#password, input[name=password]").first();
  await expect(user).toBeVisible({ timeout: 30_000 });
  await user.fill("dana");
  await pass.fill("opsgrid-dev-password");
  await expect(pass).toHaveValue("opsgrid-dev-password");
  await page.locator("#kc-login, button[type=submit]").first().click();
  await expect(page.getByRole("heading", { level: 1, name: "OpsGrid" })).toBeVisible({
    timeout: 30_000,
  });
  await expect(page.getByText(/Signed in as Dana/)).toBeVisible();
  await page.context().storageState({ path: DANA_STATE });
});
