import type { WorkOrderCommand } from "@opsgrid/api-client";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, Link } from "@tanstack/react-router";
import { ArrowLeftIcon } from "lucide-react";
import { PageHeader } from "@/components/page-header";
import { PriorityIndicator } from "@/components/priority-indicator";
import { QueryFeedback } from "@/components/query-feedback";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import {
  customersQueryOptions,
  orgKeys,
  sitesQueryOptions,
  transitionWorkOrder,
  workOrderQueryOptions,
} from "@/features/org/api";
import { STATUS_META } from "@/features/work-orders/status";

export const Route = createFileRoute("/o/$orgSlug/work-orders/$workOrderId")({
  component: WorkOrderDetailPage,
});

const COMMAND_LABELS: Record<WorkOrderCommand, string> = {
  schedule: "Schedule",
  unschedule: "Unschedule",
  dispatch: "Dispatch",
  start: "Start work",
  block: "Mark blocked",
  resume: "Resume",
  complete: "Complete",
  cancel: "Cancel work order",
};

function WorkOrderDetailPage() {
  const { orgSlug, workOrderId } = Route.useParams();
  const { membership } = Route.useRouteContext();
  const orgId = membership.organizationId;
  const query = useQuery(workOrderQueryOptions(orgId, workOrderId));
  const customers = useQuery(customersQueryOptions(orgId));
  const sites = useQuery(sitesQueryOptions(orgId));
  const qc = useQueryClient();

  const transition = useMutation({
    mutationFn: (command: WorkOrderCommand) => transitionWorkOrder(orgId, workOrderId, command),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: orgKeys.workOrder(orgId, workOrderId) });
      await qc.invalidateQueries({ queryKey: orgKeys.workOrders(orgId) });
    },
  });

  const wo = query.data;
  const customerName = customers.data?.items.find((c) => c.id === wo?.customerId)?.name;
  const siteName = sites.data?.items.find((s) => s.id === wo?.siteId)?.name;

  function run(cmd: WorkOrderCommand) {
    if (cmd === "cancel" && !window.confirm("Cancel this work order? This can't be undone.")) {
      return;
    }
    transition.mutate(cmd);
  }

  return (
    <div>
      <p className="mb-3 text-sm">
        <Link
          to="/o/$orgSlug/work-orders"
          params={{ orgSlug }}
          className="inline-flex items-center gap-1 text-accent underline-offset-2 hover:underline"
        >
          <ArrowLeftIcon aria-hidden className="size-3.5" />
          Work orders
        </Link>
      </p>
      <QueryFeedback
        query={query}
        noun="this work order"
        notFound={{
          title: "Work order not found",
          description: "It may have been removed, or the link may be wrong.",
        }}
      />
      {wo && (
        <>
          <PageHeader
            title={`WO-${wo.number} · ${wo.title}`}
            description={STATUS_META[wo.status].description}
            actions={<StatusBadge status={wo.status} />}
          />
          <dl className="mb-6 grid gap-4 rounded-lg border border-border bg-surface-1 p-4 text-sm sm:grid-cols-3">
            <div className="space-y-1">
              <dt className="text-text-secondary">Customer</dt>
              <dd className="text-text-primary">{customerName ?? "—"}</dd>
            </div>
            <div className="space-y-1">
              <dt className="text-text-secondary">Site</dt>
              <dd className="text-text-primary">{siteName ?? "—"}</dd>
            </div>
            <div className="space-y-1">
              <dt className="text-text-secondary">Priority</dt>
              <dd>
                <PriorityIndicator priority={wo.priority} />
              </dd>
            </div>
            {wo.description ? (
              <div className="space-y-1 sm:col-span-3">
                <dt className="text-text-secondary">Description</dt>
                <dd className="whitespace-pre-line text-text-primary">{wo.description}</dd>
              </div>
            ) : null}
          </dl>
          <section aria-labelledby="wo-actions">
            <h2 id="wo-actions" className="mb-2 text-sm font-semibold text-text-primary">
              Available actions
            </h2>
            <div className="flex flex-wrap gap-2">
              {wo.allowedCommands.map((cmd) => (
                <Button
                  key={cmd}
                  size="sm"
                  variant={cmd === "cancel" ? "ghost" : "primary"}
                  disabled={transition.isPending}
                  onClick={() => run(cmd)}
                >
                  {COMMAND_LABELS[cmd]}
                </Button>
              ))}
              {wo.allowedCommands.length === 0 && (
                <p className="text-sm text-text-secondary">
                  This work order is {STATUS_META[wo.status].label.toLowerCase()}; no further
                  actions are available.
                </p>
              )}
            </div>
            {transition.isError && (
              <p className="mt-3 text-sm text-danger" role="alert">
                That action didn't go through. Refresh the page and try again.
              </p>
            )}
          </section>
        </>
      )}
    </div>
  );
}
