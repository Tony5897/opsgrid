/// <reference lib="dom" />

import AxeBuilder from "@axe-core/playwright";
import { expect, type Page, test } from "@playwright/test";

const glass = ".landing-brand-mark__glass";
const brandMark = ".landing-brand-mark";
const panes = ".landing-brand-mark__panes";
const signIn = { name: "Sign in", exact: true };
const authRequired = { status: 401, json: { code: "AUTHENTICATION_REQUIRED" } };
const apiUnavailable = { status: 503, json: { code: "DEPENDENCY_UNAVAILABLE" } };
const logoSelector = 'img[src="/favicon.svg"]';
// The reveal starts only after /v1/me answers and the logo decodes, which can
// take several seconds against a freshly started stack.
const REVEAL_WAIT = 15_000;

async function observeReveal(page: Page, pause = false) {
  await page.addInitScript((holdAtMidpoint) => {
    document.addEventListener("animationstart", (event) => {
      if (event.animationName !== "landing-glass-reveal" || !(event.target instanceof Element)) {
        return;
      }
      const root = document.documentElement;
      root.dataset.revealStarts = String(Number(root.dataset.revealStarts ?? "0") + 1);
      if (holdAtMidpoint) {
        const mark = event.target.closest(".landing-brand-mark");
        for (const animation of mark?.getAnimations({ subtree: true }) ?? []) {
          animation.pause();
          animation.currentTime = 749;
        }
      }
    });
  }, pause);
}

function revealStarts(page: Page) {
  return page.evaluate(() => Number(document.documentElement.dataset.revealStarts ?? "0"));
}

test("the reveal plays once without shifting the page, then restores the plain mark", async ({
  page,
  isMobile,
}) => {
  await page.emulateMedia({
    reducedMotion: "no-preference",
    colorScheme: isMobile ? "dark" : "light",
  });
  await observeReveal(page, true);
  await page.goto("/");
  await expect.poll(() => revealStarts(page), { timeout: REVEAL_WAIT }).toBe(1);
  const mark = page.locator(brandMark);
  const logo = mark.locator("img");
  const button = page.getByRole("button", signIn);
  const heading = page.getByRole("heading", { name: "OpsGrid", exact: true });
  await page.evaluate(() => document.fonts.ready.then(() => undefined));

  const positions = () =>
    Promise.all([logo.boundingBox(), heading.boundingBox(), button.boundingBox()]);
  const before = await positions();
  // Paused mid-reveal: the overlays are drawn and nothing else has moved.
  await expect(mark.locator(panes)).toHaveCount(1);
  await expect(mark.locator(glass)).toHaveCount(1);
  expect(await positions()).toEqual(before);

  await mark.evaluate((element) => {
    for (const animation of element.getAnimations({ subtree: true })) animation.finish();
  });
  await expect(mark.locator(panes)).toHaveCount(0);
  await expect(mark.locator(glass)).toHaveCount(0);
  await expect(logo).toHaveAttribute("src", "/favicon.svg");
  expect(await positions()).toEqual(before);
  expect(await revealStarts(page)).toBe(1);
});

test("Sign in navigates while the reveal is paused halfway through", async ({ page, isMobile }) => {
  await page.emulateMedia({
    reducedMotion: "no-preference",
    colorScheme: isMobile ? "dark" : "light",
  });
  await observeReveal(page, true);
  await page.route("**/auth/login?*", (route) =>
    route.fulfill({ contentType: "text/plain", body: "Login request intercepted by test" }),
  );
  await page.goto("/");
  await expect.poll(() => revealStarts(page), { timeout: REVEAL_WAIT }).toBe(1);
  await expect(page.locator(glass)).toBeVisible();
  expect(
    await page
      .locator(glass)
      .evaluate((element) =>
        element.getAnimations().some((animation) => animation.playState === "paused"),
      ),
  ).toBe(true);
  await expect(page.locator('img[src="/favicon.svg"]')).toBeVisible();

  const button = page.getByRole("button", signIn);
  await expect(button).toBeEnabled();
  if (isMobile) {
    await button.tap();
  } else {
    await page.keyboard.press("Tab");
    await expect(button).toBeFocused();
    await page.keyboard.press("Enter");
  }
  await expect(page).toHaveURL(
    (url) => url.pathname === "/auth/login" && url.searchParams.get("returnTo") === "/",
  );
});

test("reduced motion keeps the logo static even if motion is allowed later", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  await observeReveal(page);
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "OpsGrid", exact: true })).toBeVisible();
  await expect(page.locator('img[src="/favicon.svg"]')).toBeVisible();
  await expect(page.getByRole("button", signIn)).toBeEnabled();
  await page.emulateMedia({ reducedMotion: "no-preference" });
  await expect(page.locator(glass)).toHaveCount(0);
  await expect(page.locator(panes)).toHaveCount(0);
  expect(await revealStarts(page)).toBe(0);
});

test("the reveal waits for the logo without delaying sign-in", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "no-preference" });
  await observeReveal(page, true);
  const requestStarted = Promise.withResolvers<void>();
  const releaseLogo = Promise.withResolvers<void>();
  await page.route("**/favicon.svg", async (route) => {
    requestStarted.resolve();
    await releaseLogo.promise;
    await route.continue();
  });
  try {
    await page.goto("/", { waitUntil: "domcontentloaded" });
    await requestStarted.promise;
    await expect(page.getByRole("button", signIn)).toBeEnabled();
    expect(
      await page.locator(logoSelector).evaluate((logo) => (logo as HTMLImageElement).complete),
    ).toBe(false);
    await expect(page.locator(panes)).toHaveCount(0);
    expect(await revealStarts(page)).toBe(0);
  } finally {
    releaseLogo.resolve();
  }
  await expect.poll(() => revealStarts(page), { timeout: REVEAL_WAIT }).toBe(1);
  expect(
    await page.locator(logoSelector).evaluate((logo) => (logo as HTMLImageElement).naturalWidth),
  ).toBeGreaterThan(0);
});

test("an unavailable logo leaves sign-in usable without an empty reveal", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "no-preference" });
  await observeReveal(page);
  await page.route("**/favicon.svg", (route) => route.fulfill({ status: 404 }));
  await page.goto("/");
  await expect(page.getByRole("button", signIn)).toBeEnabled();
  await expect
    .poll(() => page.locator(logoSelector).evaluate((logo) => (logo as HTMLImageElement).complete))
    .toBe(true);
  await expect(page.locator(panes)).toHaveCount(0);
  expect(await revealStarts(page)).toBe(0);
});

test("loading and API errors stay static and the first confirmed sign-out plays once", async ({
  page,
}) => {
  await page.emulateMedia({ reducedMotion: "no-preference" });
  await observeReveal(page);
  let response = apiUnavailable;
  let requested = 0;
  const initialRequest = Promise.withResolvers<void>();
  await page.route("**/v1/me", async (route) => {
    if (++requested === 1) await initialRequest.promise;
    await route.fulfill(response);
  });
  await page.goto("/");
  await expect(page.getByText("Loading…", { exact: true })).toBeVisible();
  await expect(page.locator(glass)).toHaveCount(0);
  initialRequest.resolve();
  const apiError = page.getByText(
    "We can't reach OpsGrid right now. Please try again in a moment.",
  );
  await expect(apiError).toBeVisible();
  await expect(page.getByRole("button", signIn)).toBeEnabled();
  await expect(page.locator(glass)).toHaveCount(0);

  async function refetch(nextResponse: typeof response) {
    response = nextResponse;
    await Promise.all([
      page.waitForResponse(
        (res) => new URL(res.url()).pathname === "/v1/me" && res.status() === response.status,
      ),
      page.evaluate(() => {
        window.dispatchEvent(new Event("offline"));
        window.dispatchEvent(new Event("online"));
      }),
    ]);
  }

  await refetch(authRequired);
  await expect.poll(() => revealStarts(page), { timeout: REVEAL_WAIT }).toBe(1);
  await expect(page.locator(glass)).toHaveCount(0);
  await refetch(apiUnavailable);
  await expect(apiError).toBeVisible();
  await refetch(authRequired);
  await expect(apiError).toHaveCount(0);
  await expect(page.locator(glass)).toHaveCount(0);
  expect(await revealStarts(page)).toBe(1);
});

test("reduced motion cancels a running reveal for the rest of the visit", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "no-preference" });
  await observeReveal(page, true);
  await page.goto("/");
  await expect.poll(() => revealStarts(page), { timeout: REVEAL_WAIT }).toBe(1);
  await page.emulateMedia({ reducedMotion: "reduce" });
  await expect(page.locator(glass)).toHaveCount(0);
  await expect(page.locator(panes)).toHaveCount(0);
  await page.emulateMedia({ reducedMotion: "no-preference" });
  await expect(page.locator(glass)).toHaveCount(0);
  await expect(page.locator('img[src="/favicon.svg"]')).toBeVisible();
  expect(await revealStarts(page)).toBe(1);
});

test("signed-in users with and without memberships get the static logo", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "no-preference" });
  await observeReveal(page);
  let memberships = [
    {
      organizationId: "org-1",
      slug: "cascade-facilities",
      name: "Cascade Facilities",
      role: "dispatcher",
    },
  ];
  await page.route("**/v1/me", (route) =>
    route.fulfill({ json: { user: { displayName: "Dana" }, memberships } }),
  );
  await page.goto("/");
  await expect(page.getByRole("link", { name: /Cascade Facilities/ })).toBeVisible();
  await expect(page.locator('img[src="/favicon.svg"]')).toBeVisible();
  await expect(page.locator(glass)).toHaveCount(0);
  expect(await revealStarts(page)).toBe(0);

  memberships = [];
  await page.reload();
  await expect(page.getByText(/member of any organization/)).toBeVisible();
  await expect(page.locator(glass)).toHaveCount(0);
  expect(await revealStarts(page)).toBe(0);
});

test("the signed-out page passes the accessibility scan", async ({ page, isMobile }) => {
  await page.emulateMedia({
    reducedMotion: "no-preference",
    colorScheme: isMobile ? "dark" : "light",
  });
  await observeReveal(page, true);
  await page.goto("/");
  await expect.poll(() => revealStarts(page), { timeout: REVEAL_WAIT }).toBe(1);
  const results = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"])
    .analyze();
  expect(results.violations.map((violation) => violation.id)).toEqual([]);
});
