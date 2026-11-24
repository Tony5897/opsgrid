import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, Link } from "@tanstack/react-router";
import { ClipboardListIcon, PlusIcon } from "lucide-react";
import { useMemo, useState } from "react";
import { EmptyState } from "@/components/empty-state";
import { PageHeader } from "@/components/page-header";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import {
  can,
  createWorkOrder,
  customersQueryOptions,
  orgKeys,
  sitesQueryOptions,
  workOrdersQueryOptions,
} from "@/features/org/api";
import type { WorkOrderStatus } from "@/features/work-orders/status";

export const Route = createFileRoute("/o/$orgSlug/work-orders")({
  component: WorkOrdersPage,
});

function WorkOrdersPage() {
  const { orgSlug } = Route.useParams();
  const { membership } = Route.useRouteContext();
  const orgId = membership.organizationId;
  const query = useQuery(workOrdersQueryOptions(orgId));
  const customers = useQuery(customersQueryOptions(orgId));
  const sites = useQuery(sitesQueryOptions(orgId));
  const canCreate = can(membership.permissions, "work_order.create");
  const [open, setOpen] = useState(false);
  const [title, setTitle] = useState("");
  const [customerId, setCustomerId] = useState("");
  const [siteId, setSiteId] = useState("");
  const qc = useQueryClient();

  const sitesForCustomer = useMemo(
    () => (sites.data?.items ?? []).filter((s) => s.customerId === customerId),
    [sites.data, customerId],
  );

  const create = useMutation({
    mutationFn: () =>
      createWorkOrder(orgId, {
        title: title.trim(),
        customerId,
        siteId,
        priority: "normal",
      }),
    onSuccess: async () => {
      setTitle("");
      setCustomerId("");
      setSiteId("");
      setOpen(false);
      await qc.invalidateQueries({ queryKey: orgKeys.workOrders(orgId) });
    },
  });

  return (
    <div>
      <PageHeader
        title="Work orders"
        description="Field work across customers and sites."
        actions={
          canCreate ? (
            <Button variant="primary" size="sm" onClick={() => setOpen(true)}>
              <PlusIcon aria-hidden />
              New work order
            </Button>
          ) : undefined
        }
      />

      {open && (
        <div className="mb-6 rounded-lg border border-border bg-surface-1 p-4">
          <form
            className="grid gap-3 sm:grid-cols-2"
            onSubmit={(e) => {
              e.preventDefault();
              if (title.trim() && customerId && siteId) create.mutate();
            }}
          >
            <label className="space-y-1 text-sm sm:col-span-2">
              <span className="text-text-secondary">Title</span>
              <input
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                className="h-9 w-full rounded-md border border-border bg-canvas px-3 text-text-primary outline-none focus:border-accent"
                required
              />
            </label>
            <label className="space-y-1 text-sm">
              <span className="text-text-secondary">Customer</span>
              <select
                value={customerId}
                onChange={(e) => {
                  setCustomerId(e.target.value);
                  setSiteId("");
                }}
                className="h-9 w-full rounded-md border border-border bg-canvas px-3 text-text-primary outline-none focus:border-accent"
                required
              >
                <option value="">Select…</option>
                {(customers.data?.items ?? []).map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </select>
            </label>
            <label className="space-y-1 text-sm">
              <span className="text-text-secondary">Site</span>
              <select
                value={siteId}
                onChange={(e) => setSiteId(e.target.value)}
                className="h-9 w-full rounded-md border border-border bg-canvas px-3 text-text-primary outline-none focus:border-accent"
                required
                disabled={!customerId}
              >
                <option value="">Select…</option>
                {sitesForCustomer.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name}
                  </option>
                ))}
              </select>
            </label>
            <div className="flex gap-2 sm:col-span-2">
              <Button type="submit" variant="primary" size="sm" disabled={create.isPending}>
                Create
              </Button>
              <Button type="button" size="sm" onClick={() => setOpen(false)}>
                Cancel
              </Button>
            </div>
            {create.isError && (
              <p className="text-sm text-danger sm:col-span-2" role="alert">
                Could not create work order. Try again.
              </p>
            )}
          </form>
        </div>
      )}

      {query.isLoading && <p className="text-sm text-text-secondary">Loading…</p>}
      {query.isError && (
        <p className="text-sm text-danger" role="alert">
          Could not load work orders.
        </p>
      )}
      {query.data && query.data.items.length === 0 && (
        <EmptyState
          icon={ClipboardListIcon}
          title="No work orders yet"
          description="Draft work orders appear here once created for a customer site."
        />
      )}
      {query.data && query.data.items.length > 0 && (
        <div className="overflow-x-auto rounded-lg border border-border">
          <table className="w-full min-w-[40rem] text-left text-sm">
            <thead className="border-b border-border bg-surface-2 text-text-secondary">
              <tr>
                <th className="px-4 py-2.5 font-medium">Number</th>
                <th className="px-4 py-2.5 font-medium">Title</th>
                <th className="px-4 py-2.5 font-medium">Status</th>
                <th className="px-4 py-2.5 font-medium">Priority</th>
              </tr>
            </thead>
            <tbody>
              {query.data.items.map((wo) => (
                <tr key={wo.id} className="border-b border-border last:border-0">
                  <td className="px-4 py-2.5 font-mono text-text-secondary">
                    <Link
                      to="/o/$orgSlug/work-orders/$workOrderId"
                      params={{ orgSlug, workOrderId: wo.id }}
                      className="text-accent underline-offset-2 hover:underline"
                    >
                      WO-{wo.number}
                    </Link>
                  </td>
                  <td className="px-4 py-2.5 font-medium text-text-primary">{wo.title}</td>
                  <td className="px-4 py-2.5">
                    <StatusBadge status={wo.status as WorkOrderStatus} />
                  </td>
                  <td className="px-4 py-2.5 capitalize text-text-secondary">{wo.priority}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
