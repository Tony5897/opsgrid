import { ApiError } from "@opsgrid/api-client";
import type { UseQueryResult } from "@tanstack/react-query";
import { LockIcon, SearchXIcon, TriangleAlertIcon } from "lucide-react";
import { EmptyState } from "@/components/empty-state";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";

export function isForbidden(error: unknown): boolean {
  return error instanceof ApiError && (error.status === 403 || error.code === "FORBIDDEN");
}

export function isNotFound(error: unknown): boolean {
  return (
    error instanceof ApiError &&
    (error.code === "RESOURCE_NOT_FOUND" || error.code === "TENANT_NOT_FOUND")
  );
}

/** Rows of skeleton bars shaped like the tables they stand in for. */
export function TableSkeleton({ rows = 5 }: { rows?: number }) {
  return (
    <div className="overflow-hidden rounded-lg border border-border">
      <span className="sr-only" role="status">
        Loading…
      </span>
      <div className="border-b border-border bg-surface-2 px-4 py-3">
        <Skeleton className="h-3 w-40" />
      </div>
      {Array.from({ length: rows }, (_, i) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: static placeholder rows
        <div key={i} className="flex gap-6 border-b border-border px-4 py-3 last:border-0">
          <Skeleton className="h-3.5 w-20" />
          <Skeleton className="h-3.5 flex-1" />
          <Skeleton className="h-3.5 w-24" />
        </div>
      ))}
    </div>
  );
}

export function NoAccessState() {
  return (
    <EmptyState
      icon={LockIcon}
      title="You don't have access to this area"
      description="Your role in this organization doesn't include it. An organization admin can change your role."
    />
  );
}

/**
 * Loading, no-access, not-found and error states for a query, so every page
 * handles them the same way. Once data has arrived it renders nothing, except
 * a small notice if a background refresh fails (the page keeps showing the
 * last loaded data).
 */
export function QueryFeedback({
  query,
  noun,
  notFound,
}: {
  query: Pick<
    UseQueryResult<unknown>,
    "data" | "isPending" | "isError" | "error" | "refetch" | "isFetching"
  >;
  /** Plural, lower-case resource name, e.g. "work orders". */
  noun: string;
  /** Shown instead of the generic error when the resource does not exist. */
  notFound?: { title: string; description: string };
}) {
  if (query.isPending && !query.isError) return <TableSkeleton />;
  if (!query.isError) return null;
  if (query.data !== undefined) {
    return (
      <div className="mb-3 flex items-center justify-between gap-3 rounded-md border border-border bg-surface-2 px-3 py-2 text-sm text-text-secondary">
        <span role="status">Couldn't refresh {noun}. Showing the last loaded data.</span>
        <Button
          size="sm"
          variant="ghost"
          onClick={() => void query.refetch()}
          disabled={query.isFetching}
        >
          Retry
        </Button>
      </div>
    );
  }
  if (isForbidden(query.error)) return <NoAccessState />;
  if (notFound && isNotFound(query.error)) {
    return (
      <EmptyState icon={SearchXIcon} title={notFound.title} description={notFound.description} />
    );
  }
  return (
    <EmptyState
      icon={TriangleAlertIcon}
      title={`We couldn't load ${noun}`}
      description="Check your connection and try again."
      action={
        <Button size="sm" onClick={() => void query.refetch()} disabled={query.isFetching}>
          Try again
        </Button>
      }
    />
  );
}
