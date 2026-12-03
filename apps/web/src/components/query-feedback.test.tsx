import { ApiError } from "@opsgrid/api-client";
import { describe, expect, it, vi } from "vitest";
import { render } from "vitest-browser-react";
import { QueryFeedback } from "./query-feedback";

type Query = Parameters<typeof QueryFeedback>[0]["query"];

function query(overrides: Partial<Query>): Query {
  return {
    data: undefined,
    isPending: false,
    isError: false,
    error: null,
    isFetching: false,
    refetch: vi.fn(),
    ...overrides,
  } as Query;
}

describe("QueryFeedback", () => {
  it("renders nothing once data has loaded", async () => {
    const screen = await render(
      <QueryFeedback query={query({ data: { items: [] } })} noun="customers" />,
    );
    expect(screen.container.textContent).toBe("");
  });

  it("offers a retry when the first load fails", async () => {
    const refetch = vi.fn();
    const screen = await render(
      <QueryFeedback
        query={query({ isError: true, error: new Error("offline"), refetch })}
        noun="customers"
      />,
    );
    await expect.element(screen.getByText("We couldn't load customers")).toBeVisible();
    await screen.getByRole("button", { name: "Try again" }).click();
    expect(refetch).toHaveBeenCalledOnce();
  });

  it("keeps showing loaded data when a background refresh fails", async () => {
    const screen = await render(
      <QueryFeedback
        query={query({ data: { items: [] }, isError: true, error: new Error("offline") })}
        noun="customers"
      />,
    );
    await expect
      .element(screen.getByRole("status"))
      .toHaveTextContent("Couldn't refresh customers. Showing the last loaded data.");
    expect(screen.getByText("We couldn't load customers").query()).toBeNull();
  });

  it("explains missing access instead of a generic error", async () => {
    const forbidden = new ApiError({
      type: "about:blank",
      status: 403,
      code: "FORBIDDEN",
      title: "Forbidden",
    });
    const screen = await render(
      <QueryFeedback query={query({ isError: true, error: forbidden })} noun="audit events" />,
    );
    await expect.element(screen.getByText("You don't have access to this area")).toBeVisible();
  });
});
