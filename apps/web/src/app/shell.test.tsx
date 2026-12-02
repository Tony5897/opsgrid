import { setRedirectOnAuthRequired } from "@opsgrid/api-client";
import { QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import axe from "axe-core";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { page, userEvent } from "vitest/browser";
import { render } from "vitest-browser-react";
import { TooltipProvider } from "@/components/ui/tooltip";
import { meKeys } from "@/features/auth/me";
import { routeTree } from "@/routeTree.gen";
import { createQueryClient } from "./query-client";

const cascadeMe = {
  user: {
    id: "01939a10-0002-7000-8000-000000000002",
    displayName: "Dana Reyes",
    email: "dana@cascade.example",
  },
  memberships: [
    {
      organizationId: "01939a00-0001-7000-8000-000000000001",
      slug: "cascade-facilities",
      name: "Cascade Facilities",
      role: "dispatcher" as const,
      permissions: [
        "customer.read",
        "asset.read",
        "work_order.read",
        "work_order.create",
        "work_order.update",
        "work_order.assign",
        "schedule.read",
        "schedule.manage",
        "report.read",
      ],
    },
  ],
};

async function renderAt(path: string) {
  const queryClient = createQueryClient();
  queryClient.setQueryData(meKeys.detail(), cascadeMe);
  const router = createRouter({
    routeTree,
    context: { queryClient },
    history: createMemoryHistory({ initialEntries: [path] }),
  });
  const screen = await render(
    <QueryClientProvider client={queryClient}>
      <TooltipProvider>
        <RouterProvider router={router} />
      </TooltipProvider>
    </QueryClientProvider>,
  );
  return { screen, router };
}

// Shell tests never talk to a real API: tenant lists come back empty.
function emptyListResponse(): Response {
  return new Response(JSON.stringify({ items: [] }), {
    headers: { "Content-Type": "application/json" },
  });
}

beforeEach(() => {
  setRedirectOnAuthRequired(false);
  vi.stubGlobal(
    "fetch",
    vi.fn(async () => emptyListResponse()),
  );
});

afterEach(async () => {
  vi.unstubAllGlobals();
  setRedirectOnAuthRequired(true);
  await page.viewport(1280, 800);
});

describe("application shell", () => {
  it("renders the page heading and marks the active nav item", async () => {
    const { screen } = await renderAt("/o/cascade-facilities/dispatch");
    await expect.element(screen.getByRole("heading", { level: 1, name: "Dispatch" })).toBeVisible();
    const active = screen
      .getByRole("navigation", { name: "Primary" })
      .getByRole("link", { name: "Dispatch" });
    await expect.element(active).toHaveAttribute("aria-current", "page");
    expect(document.title).toBe("Dispatch · OpsGrid");
  });

  it("moves focus to the new page heading after navigation", async () => {
    const { screen } = await renderAt("/o/cascade-facilities/dispatch");
    await screen
      .getByRole("navigation", { name: "Primary" })
      .getByRole("link", { name: "Assets" })
      .click();
    const h1 = screen.getByRole("heading", { level: 1, name: "Assets" });
    await expect.element(h1).toBeVisible();
    await expect.poll(() => document.activeElement?.textContent).toBe("Assets");
  });

  it("provides a skip link to the main content", async () => {
    const { screen } = await renderAt("/o/cascade-facilities");
    const skip = screen.getByRole("link", { name: "Skip to main content" });
    await expect.element(skip).toHaveAttribute("href", "#main-content");
  });

  it("rejects malformed organization slugs with the not-found page", async () => {
    const { screen } = await renderAt("/o/Not_A_Slug!/dispatch");
    await expect.element(screen.getByRole("heading", { name: "Page not found" })).toBeVisible();
  });

  it("rejects orgs the caller is not a member of", async () => {
    const { screen } = await renderAt("/o/northstar-mechanical/dispatch");
    await expect.element(screen.getByRole("heading", { name: "Page not found" })).toBeVisible();
  });

  it("hides Platform health without platform.operate", async () => {
    const { screen } = await renderAt("/o/cascade-facilities/dispatch");
    await expect
      .element(
        screen.getByRole("navigation", { name: "Primary" }).getByRole("link", { name: "Dispatch" }),
      )
      .toBeVisible();
    expect(
      screen.getByRole("navigation", { name: "Primary" }).elements()[0]?.textContent ?? "",
    ).not.toMatch(/Platform health/);
  });

  it("only lists areas the caller's role can open", async () => {
    const { screen } = await renderAt("/o/cascade-facilities/dispatch");
    const nav = screen.getByRole("navigation", { name: "Primary" });
    await expect.element(nav.getByRole("link", { name: "Work orders" })).toBeVisible();
    const text = nav.elements()[0]?.textContent ?? "";
    // Dispatchers have no audit.read, member.read or organization.read.
    expect(text).not.toMatch(/Audit log/);
    expect(text).not.toMatch(/Team/);
    expect(text).not.toMatch(/Settings/);
  });

  it("opens the page jumper with Ctrl+K and navigates with the keyboard", async () => {
    const { screen } = await renderAt("/o/cascade-facilities/dispatch");
    await expect.element(screen.getByRole("heading", { level: 1, name: "Dispatch" })).toBeVisible();
    await userEvent.keyboard("{Control>}k{/Control}");
    const input = screen.getByRole("combobox", { name: "Go to a page" });
    await expect.element(input).toHaveFocus();
    // "customers" also appears in the Work orders description; the title match wins.
    await userEvent.keyboard("customers");
    await expect
      .element(screen.getByRole("option", { name: "Customers" }))
      .toHaveAttribute("aria-selected", "true");
    await userEvent.keyboard("{Enter}");
    await expect
      .element(screen.getByRole("heading", { level: 1, name: "Customers" }))
      .toBeVisible();
  });

  it("has no detectable accessibility violations (axe, WCAG 2.2 AA)", async () => {
    const { screen } = await renderAt("/o/cascade-facilities/work-orders");
    await expect
      .element(screen.getByRole("heading", { level: 1, name: "Work orders" }))
      .toBeVisible();
    const results = await axe.run(document.body, {
      runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"] },
    });
    const summary = results.violations.map((v) => `${v.id}: ${v.nodes.length} node(s) — ${v.help}`);
    expect(summary).toEqual([]);
  });

  it("on narrow screens, navigation lives in a focus-trapped sheet", async () => {
    await page.viewport(390, 844);
    const { screen } = await renderAt("/o/cascade-facilities/dispatch");
    await screen.getByRole("button", { name: "Open navigation" }).click();
    await expect.element(screen.getByRole("dialog")).toBeVisible();
  });
});
