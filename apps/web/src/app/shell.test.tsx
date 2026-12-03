import { type Me, setRedirectOnAuthRequired } from "@opsgrid/api-client";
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

const ORG_ID = "01939a00-0001-7000-8000-000000000001";

const cascadeMe: Me = {
  user: {
    id: "01939a10-0002-7000-8000-000000000002",
    displayName: "Dana Reyes",
    email: "dana@cascade.example",
  },
  memberships: [
    {
      organizationId: ORG_ID,
      slug: "cascade-facilities",
      name: "Cascade Facilities",
      role: "dispatcher",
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

const viewerMe: Me = {
  user: cascadeMe.user,
  memberships: [
    {
      organizationId: ORG_ID,
      slug: "cascade-facilities",
      name: "Cascade Facilities",
      role: "viewer",
      permissions: ["customer.read", "asset.read", "work_order.read", "schedule.read"],
    },
  ],
};

const WO_ID = "01939c00-0000-7000-8000-000000000007";
const draftWorkOrder = {
  id: WO_ID,
  organizationId: ORG_ID,
  number: 7,
  title: "Rooftop unit check",
  status: "draft",
  priority: "normal",
  customerId: "01939b10-0000-7000-8000-000000000001",
  siteId: "01939b20-0000-7000-8000-000000000001",
  allowedCommands: ["schedule", "cancel"],
  version: 1,
  createdAt: "2026-01-01T00:00:00Z",
  updatedAt: "2026-01-01T00:00:00Z",
};

async function renderAt(path: string, me: Me = cascadeMe) {
  const queryClient = createQueryClient();
  queryClient.setQueryData(meKeys.detail(), me);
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

// Shell tests never talk to a real API. Tenant list GETs come back empty,
// `extraRoutes` answers specific GETs, and any other request is recorded and
// fails the test, so a wrong path or an unintended mutation cannot pass.
const LIST_GET = /^\/v1\/organizations\/[^/]+\/(customers|sites|assets|work-orders|audit)$/;
let extraRoutes: Record<string, unknown> = {};
let unexpectedRequests: string[] = [];

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": status < 400 ? "application/json" : "application/problem+json" },
  });
}

beforeEach(() => {
  setRedirectOnAuthRequired(false);
  extraRoutes = {};
  unexpectedRequests = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = new URL(
        typeof input === "string" ? input : input instanceof URL ? input.href : input.url,
        window.location.origin,
      );
      const method = (
        init?.method ?? (input instanceof Request ? input.method : "GET")
      ).toUpperCase();
      if (method === "GET" && LIST_GET.test(url.pathname)) return json({ items: [] });
      if (method === "GET" && url.pathname in extraRoutes) return json(extraRoutes[url.pathname]);
      unexpectedRequests.push(`${method} ${url.pathname}`);
      return json({ status: 500, code: "INTERNAL_ERROR", title: "Unexpected test request" }, 500);
    }),
  );
});

afterEach(async () => {
  expect(unexpectedRequests).toEqual([]);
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

  it("clears the page jumper when Ctrl+K closes it", async () => {
    const { screen } = await renderAt("/o/cascade-facilities/dispatch");
    await expect.element(screen.getByRole("heading", { level: 1, name: "Dispatch" })).toBeVisible();
    await userEvent.keyboard("{Control>}k{/Control}");
    const input = screen.getByRole("combobox", { name: "Go to a page" });
    await expect.element(input).toHaveFocus();
    await userEvent.keyboard("sit");
    await expect.element(input).toHaveValue("sit");
    await userEvent.keyboard("{Control>}k{/Control}");
    await expect.element(input).not.toBeInTheDocument();
    await userEvent.keyboard("{Control>}k{/Control}");
    await expect.element(screen.getByRole("combobox", { name: "Go to a page" })).toHaveValue("");
  });

  it("offers work-order actions only to roles that can change work orders", async () => {
    extraRoutes[`/v1/organizations/${ORG_ID}/work-orders/${WO_ID}`] = draftWorkOrder;
    const { screen } = await renderAt(`/o/cascade-facilities/work-orders/${WO_ID}`, viewerMe);
    await expect
      .element(screen.getByRole("heading", { level: 1, name: /Rooftop unit check/ }))
      .toBeVisible();
    await expect
      .element(screen.getByText("You can view this work order, but your role can't change it."))
      .toBeVisible();
    expect(screen.getByRole("button", { name: "Schedule" }).query()).toBeNull();
  });

  it("asks before cancelling a work order, and keeping it sends nothing", async () => {
    extraRoutes[`/v1/organizations/${ORG_ID}/work-orders/${WO_ID}`] = draftWorkOrder;
    const { screen } = await renderAt(`/o/cascade-facilities/work-orders/${WO_ID}`);
    await screen.getByRole("button", { name: "Cancel work order" }).click();
    const dialog = screen.getByRole("alertdialog", { name: "Cancel WO-7?" });
    await expect.element(dialog).toBeVisible();
    await dialog.getByRole("button", { name: "Keep work order" }).click();
    await expect.element(dialog).not.toBeInTheDocument();
    // No POST: the stub would have recorded it as unexpected.
  });

  it("shows not found for a malformed work-order link without calling the API", async () => {
    const { screen } = await renderAt("/o/cascade-facilities/work-orders/not-a-uuid");
    await expect
      .element(screen.getByRole("heading", { level: 1, name: "Work order not found" }))
      .toBeVisible();
    expect(document.title).toBe("Work order not found · OpsGrid");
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
