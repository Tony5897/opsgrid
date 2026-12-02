import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";
import { DANA_STATE } from "./auth-state";

test.describe("foundation smoke", () => {
  test("landing page loads with strict security headers and Sign in", async ({ page }) => {
    const response = await page.goto("/");
    expect(response?.status()).toBe(200);
    const headers = response?.headers() ?? {};
    expect(headers["content-security-policy"]).toContain("script-src 'self'");
    expect(headers["content-security-policy"]).toContain("frame-ancestors 'none'");
    expect(headers["x-content-type-options"]).toBe("nosniff");
    expect(headers["x-request-id"]).toMatch(/^req_/);
    await expect(page.getByRole("heading", { level: 1, name: "OpsGrid" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Sign in" })).toBeVisible();
  });

  test("unauthenticated org deep link redirects to login", async ({ page }) => {
    await page.goto("/o/cascade-facilities/work-orders");
    // beforeLoad → /v1/me 401 → assign /auth/login → Keycloak or BFF login.
    await expect(page).toHaveURL(/\/auth\/login|openid-connect|realms\/opsgrid/, {
      timeout: 30_000,
    });
  });

  test("unknown API routes require auth when anonymous", async ({ request }) => {
    const res = await request.get("/v1/does-not-exist");
    expect(res.status()).toBe(401);
    expect(res.headers()["content-type"]).toContain("application/problem+json");
    const body = await res.json();
    expect(body.code).toBe("AUTHENTICATION_REQUIRED");
    expect(body.requestId).toMatch(/^req_/);
  });

  test("API meta endpoint reports the build", async ({ request }) => {
    const res = await request.get("/v1/meta");
    expect(res.ok()).toBe(true);
    expect(await res.json()).toMatchObject({ service: "opsgrid" });
  });

  test("GET /v1/me without session is 401", async ({ request }) => {
    const res = await request.get("/v1/me");
    expect(res.status()).toBe(401);
    expect(await res.json()).toMatchObject({ code: "AUTHENTICATION_REQUIRED" });
  });

  test("cross-site POST is rejected (CSRF)", async ({ request }) => {
    const res = await request.post("/v1/meta", {
      headers: { "Sec-Fetch-Site": "cross-site", "X-OpsGrid-CSRF": "1" },
    });
    expect(res.status()).toBe(403);
  });

  test("a failed sign-in shows a message once, then clears it from the URL", async ({ page }) => {
    await page.goto("/?authError=1");
    await expect(page.getByRole("alert")).toHaveText("We couldn't sign you in. Please try again.");
    await expect(page).toHaveURL((url) => !url.searchParams.has("authError"));
    await expect(page.getByRole("button", { name: "Sign in" })).toBeVisible();
  });

  test("keyboard: landing Sign in is reachable", async ({ page, isMobile }) => {
    test.skip(isMobile, "physical keyboard flow");
    await page.goto("/");
    await expect(page.getByRole("button", { name: "Sign in" })).toBeVisible();
    await page.bringToFront();
    await page.locator("body").evaluate((el) => el.focus());
    await page.keyboard.press("Tab");
    // Skip link or Sign in depending on focus order.
    const skip = page.getByRole("link", { name: "Skip to main content" });
    if (await skip.count()) {
      await expect(skip).toBeFocused();
    } else {
      await expect(page.getByRole("button", { name: "Sign in" })).toBeFocused();
    }
  });
});

test.describe("authenticated console (Keycloak)", () => {
  test.use({ storageState: DANA_STATE });

  test("dana sees Cascade data and opens a work order", async ({ page }) => {
    await page.goto("/");
    await page.getByRole("link", { name: /Cascade Facilities/ }).click();

    // Overview loads tenant data (regression: tenant routes once answered 401).
    await expect(page.getByRole("heading", { level: 1, name: "Overview" })).toBeVisible();
    await expect(page.getByText("Quarterly chiller inspection")).toBeVisible();

    const results = await new AxeBuilder({ page })
      .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"])
      .analyze();
    expect(results.violations.map((v) => `${v.id} (${v.nodes.length})`)).toEqual([]);

    await page.goto("/o/cascade-facilities/work-orders");
    await expect(page.getByRole("heading", { level: 1, name: "Work orders" })).toBeVisible();
    await page.getByRole("link", { name: "WO-1", exact: true }).click();
    await expect(
      page.getByRole("heading", { level: 1, name: /WO-1 · Quarterly chiller inspection/ }),
    ).toBeVisible();
    await expect(page.getByRole("heading", { name: "Available actions" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Schedule" })).toBeVisible();
  });

  test("dana jumps between pages with the keyboard", async ({ page, isMobile }) => {
    test.skip(isMobile, "physical keyboard flow");
    await page.goto("/o/cascade-facilities/work-orders");
    await expect(page.getByRole("heading", { level: 1, name: "Work orders" })).toBeVisible();
    await page.keyboard.press("ControlOrMeta+k");
    const input = page.getByRole("combobox", { name: "Go to a page" });
    await expect(input).toBeFocused();
    await input.pressSequentially("customers");
    await page.keyboard.press("Enter");
    await expect(page.getByRole("heading", { level: 1, name: "Customers" })).toBeVisible();
    await expect(page.getByRole("cell", { name: "Harbor Retail Group" })).toBeVisible();
  });
});
