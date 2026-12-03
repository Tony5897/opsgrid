import { mkdir, rename, rm } from "node:fs/promises";
import path from "node:path";
import { chromium, type Page } from "playwright";

const baseURL = process.env.E2E_BASE_URL ?? "http://localhost:8080";
const outputDirectory = path.resolve("test-results/demo");
const outputPath = path.join(outputDirectory, "demo.webm");

const pause = (milliseconds = 6_000) => new Promise((resolve) => setTimeout(resolve, milliseconds));

async function signIn(page: Page, username: string) {
  await page.getByRole("button", { name: "Sign in" }).click();
  await page.waitForURL(/realms\/opsgrid/, { timeout: 30_000 });
  await page.locator("#username, input[name=username]").first().pressSequentially(username, {
    delay: 90,
  });
  await page.locator("#password, input[name=password]").first().fill("opsgrid-dev-password");
  await pause(1_500);
  await page.locator("#kc-login, button[type=submit]").first().click();
  await page.getByText(new RegExp(`Signed in as ${username}`, "i")).waitFor({ timeout: 30_000 });
}

await rm(outputDirectory, { recursive: true, force: true });
await mkdir(outputDirectory, { recursive: true });

const browser = await chromium.launch();
const context = await browser.newContext({
  viewport: { width: 1_280, height: 720 },
  recordVideo: { dir: outputDirectory, size: { width: 1_280, height: 720 } },
});
const page = await context.newPage();
const video = page.video();
const pageProblems: string[] = [];
page.on("pageerror", (error) => pageProblems.push(error.message));
page.on("console", (message) => {
  if (message.type() === "error" && /Content Security Policy/i.test(message.text())) {
    pageProblems.push(message.text());
  }
});

try {
  await page.goto(baseURL);
  await page.getByRole("heading", { level: 1, name: "OpsGrid" }).waitFor();
  await pause();

  await signIn(page, "dana");
  await pause(4_000);

  await page.getByRole("link", { name: /Cascade Facilities/ }).click();
  await page.getByRole("heading", { level: 1, name: "Overview" }).waitFor();
  await pause(7_000);

  await page.getByRole("link", { name: "Work orders", exact: true }).click();
  await page.getByRole("heading", { level: 1, name: "Work orders" }).waitFor();
  await pause(7_000);

  await page.getByRole("link", { name: "WO-1", exact: true }).click();
  await page
    .getByRole("heading", { level: 1, name: /WO-1 · Quarterly chiller inspection/ })
    .waitFor();
  await pause(7_000);

  const lifecycleAction = page
    .getByRole("button", {
      name: /^(Schedule|Unschedule|Dispatch|Start work|Mark blocked|Resume|Complete)$/,
    })
    .first();
  await lifecycleAction.waitFor();
  const transitionResponse = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" &&
      /\/work-orders\/[^/]+\/(schedule|unschedule|dispatch|start|block|resume|complete)$/.test(
        new URL(response.url()).pathname,
      ),
  );
  await lifecycleAction.click();
  const response = await transitionResponse;
  if (!response.ok()) throw new Error(`Lifecycle action failed with ${response.status()}`);
  await pause(7_000);

  await page.keyboard.press("Control+k");
  const pageJumper = page.getByRole("combobox", { name: "Go to a page" });
  await pageJumper.pressSequentially("customers", { delay: 100 });
  await pause(4_000);
  await page.keyboard.press("Enter");
  await page.getByRole("heading", { level: 1, name: "Customers" }).waitFor();
  await pause(6_000);

  await page.getByRole("button", { name: "Account and display settings" }).click();
  await page.getByRole("menuitem", { name: "Sign out" }).click();
  await page.getByRole("button", { name: "Sign in" }).waitFor({ timeout: 30_000 });
  await context.clearCookies();

  await signIn(page, "owen");
  await page.getByRole("link", { name: /Cascade Facilities/ }).click();
  await page.getByRole("heading", { level: 1, name: "Overview" }).waitFor();
  await pause(4_000);
  await page.getByRole("link", { name: "Audit log", exact: true }).first().click();
  await page.getByRole("heading", { level: 1, name: "Audit log" }).waitFor();
  await pause(8_000);

  if (pageProblems.length > 0) throw new Error(`Browser errors: ${pageProblems.join("; ")}`);
} finally {
  await context.close();
  await browser.close();
}

if (!video) throw new Error("Playwright did not create a video");
await rename(await video.path(), outputPath);
