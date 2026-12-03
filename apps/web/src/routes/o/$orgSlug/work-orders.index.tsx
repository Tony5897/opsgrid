import type { WorkOrderPriority } from "@opsgrid/api-client";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, Link } from "@tanstack/react-router";
import { ClipboardListIcon, PlusIcon } from "lucide-react";
import { useMemo, useState } from "react";
import { EmptyState } from "@/components/empty-state";
import { PageHeader } from "@/components/page-header";
import { PriorityIndicator } from "@/components/priority-indicator";
import { QueryFeedback } from "@/components/query-feedback";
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
import { PRIORITIES, PRIORITY_META } from "@/features/work-orders/status";
import { useReturnFocus } from "@/lib/use-return-focus";

export const Route = createFileRoute("/o/$orgSlug/work-orders/")({
  component: WorkOrdersPage,
});

const fieldClass =
  "h-9 w-full rounded-md border border-border bg-canvas px-3 text-text-primary outline-none focus:border-accent disabled:opacity-60";

function WorkOrdersPage() {
  const { orgSlug } = Route.useParams();
  const { membership } = Route.useRouteContext();
  const orgId = membership.organizationId;
  const query = useQuery(workOrdersQueryOptions(orgId));
  const canCreate = can(membership.permissions, "work_order.create");
  const [open, setOpen] = useState(false);
  const newButton = useReturnFocus<HTMLButtonElement>(open);

  return (
    <div>
      <PageHeader
        title="Work orders"
        description="Every job across customers and sites, with its lifecycle status."
        actions={
          canCreate && !open ? (
            <Button ref={newButton} variant="primary" size="sm" onClick={() => setOpen(true)}>
              <PlusIcon aria-hidden />
              New work order
            </Button>
          ) : undefined
        }
      />

      {open && <NewWorkOrderForm orgId={orgId} onDone={() => setOpen(false)} />}

      <QueryFeedback query={query} noun="work orders" />
      {query.data && query.data.items.length === 0 && (
        <EmptyState
          icon={ClipboardListIcon}
          title="No work orders yet"
          description={
            canCreate
              ? "Create one for a customer site to start tracking the job."
              : "Work orders appear here once a dispatcher creates them."
          }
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
                    <StatusBadge status={wo.status} />
                  </td>
                  <td className="px-4 py-2.5 text-text-secondary">
                    <PriorityIndicator priority={wo.priority} />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

function NewWorkOrderForm({ orgId, onDone }: { orgId: string; onDone: () => void }) {
  const customers = useQuery(customersQueryOptions(orgId));
  const sites = useQuery(sitesQueryOptions(orgId));
  const [title, setTitle] = useState("");
  const [customerId, setCustomerId] = useState("");
  const [siteId, setSiteId] = useState("");
  const [priority, setPriority] = useState<WorkOrderPriority>("normal");
  const qc = useQueryClient();

  const sitesForCustomer = useMemo(
    () => (sites.data?.items ?? []).filter((s) => s.customerId === customerId),
    [sites.data, customerId],
  );
  const customerHasNoSites = customerId !== "" && sites.isSuccess && sitesForCustomer.length === 0;

  const create = useMutation({
    mutationFn: () => createWorkOrder(orgId, { title: title.trim(), customerId, siteId, priority }),
    onSuccess: async () => {
      await Promise.all([
        qc.invalidateQueries({ queryKey: orgKeys.workOrders(orgId), exact: true }),
        qc.invalidateQueries({ queryKey: orgKeys.audit(orgId) }),
      ]);
      onDone();
    },
  });

  return (
    <div className="mb-6 rounded-lg border border-border bg-surface-1 p-4">
      <form
        aria-label="New work order"
        className="grid gap-3 sm:grid-cols-2"
        onSubmit={(e) => {
          e.preventDefault();
          if (title.trim() && customerId && siteId) create.mutate();
        }}
      >
        <label className="space-y-1 text-sm sm:col-span-2">
          <span className="text-text-secondary">Title</span>
          <input
            // biome-ignore lint/a11y/noAutofocus: the user just asked to create one
            autoFocus
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            className={fieldClass}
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
            className={fieldClass}
            required
          >
            <option value="">Select a customer…</option>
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
            className={fieldClass}
            required
            disabled={!customerId || customerHasNoSites}
            aria-describedby={customerHasNoSites ? "wo-no-sites" : undefined}
          >
            <option value="">{customerId ? "Select a site…" : "Choose a customer first"}</option>
            {sitesForCustomer.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
          {customerHasNoSites && (
            <span id="wo-no-sites" className="block text-xs text-text-secondary">
              This customer has no sites yet.
            </span>
          )}
        </label>
        <label className="space-y-1 text-sm">
          <span className="text-text-secondary">Priority</span>
          <select
            value={priority}
            onChange={(e) => setPriority(e.target.value as WorkOrderPriority)}
            className={fieldClass}
          >
            {PRIORITIES.map((p) => (
              <option key={p} value={p}>
                {PRIORITY_META[p].label}
              </option>
            ))}
          </select>
        </label>
        <div className="flex items-end gap-2">
          <Button type="submit" variant="primary" size="sm" disabled={create.isPending}>
            Create work order
          </Button>
          <Button type="button" size="sm" onClick={onDone}>
            Cancel
          </Button>
        </div>
        {create.isError && (
          <p className="text-sm text-danger sm:col-span-2" role="alert">
            We couldn't create the work order. Check the fields and try again.
          </p>
        )}
      </form>
    </div>
  );
}
