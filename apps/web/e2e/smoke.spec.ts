import AxeBuilder from "@axe-core/playwright";
import { expect, type Page, test } from "@playwright/test";
import { DANA_STATE } from "./auth-state";

/**
 * Collects Content Security Policy violations and uncaught page errors. The
 * strict CSP must never block the app's own assets, so any entry is a bug.
 * (Expected 401s from anonymous /v1/me also log console errors; those are
 * deliberately not collected.)
 */
function collectPageProblems(page: Page): string[] {
  const problems: string[] = [];
  page.on("console", (msg) => {
    if (msg.type() === "error" && /Content Security Policy/i.test(msg.text())) {
      problems.push(msg.text().slice(0, 160));
    }
  });
  page.on("pageerror", (err) => problems.push(`uncaught: ${err.message}`));
  return problems;
}

test.describe("foundation smoke", () => {
  test("landing page loads with strict security headers and Sign in", async ({ page }) => {
    const problems = collectPageProblems(page);
    const response = await page.goto("/");
    expect(response?.status()).toBe(200);
    const headers = response?.headers() ?? {};
    expect(headers["content-security-policy"]).toContain("script-src 'self'");
    expect(headers["content-security-policy"]).toContain("frame-ancestors 'none'");
    expect(headers["x-content-type-options"]).toBe("nosniff");
    expect(headers["x-request-id"]).toMatch(/^req_/);
    await expect(page.getByRole("heading", { level: 1, name: "OpsGrid" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Sign in" })).toBeVisible();
    await page.waitForLoadState("networkidle");
    expect(problems).toEqual([]);
  });

  test("unauthenticated org deep link redirects to login", async ({ page }) => {
    const login = page.waitForRequest((req) => new URL(req.url()).pathname === "/auth/login");
    await page.goto("/o/cascade-facilities/work-orders?status=draft");
    // The deep link survives the round trip through sign-in.
    expect(new URL((await login).url()).searchParams.get("returnTo")).toBe(
      "/o/cascade-facilities/work-orders?status=draft",
    );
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
    // The landing page has a single control, so the first Tab reaches it.
    await expect(page.getByRole("button", { name: "Sign in" })).toBeFocused();
  });
});

test.describe("authenticated console (Keycloak)", () => {
  test.use({ storageState: DANA_STATE });

  test("dana sees Cascade data and opens a work order", async ({ page }) => {
    const problems = collectPageProblems(page);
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
    await expect(page.getByRole("button", { name: "Schedule", exact: true })).toBeVisible();
    expect(problems).toEqual([]);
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
