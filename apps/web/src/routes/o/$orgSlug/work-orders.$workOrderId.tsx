import type { WorkOrderCommand } from "@opsgrid/api-client";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, Link } from "@tanstack/react-router";
import { PageHeader } from "@/components/page-header";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { orgKeys, transitionWorkOrder, workOrderQueryOptions } from "@/features/org/api";
import type { WorkOrderStatus } from "@/features/work-orders/status";

export const Route = createFileRoute("/o/$orgSlug/work-orders/$workOrderId")({
  component: WorkOrderDetailPage,
});

const COMMAND_LABELS: Record<WorkOrderCommand, string> = {
  schedule: "Schedule",
  unschedule: "Unschedule",
  dispatch: "Dispatch",
  start: "Start",
  block: "Block",
  resume: "Resume",
  complete: "Complete",
  cancel: "Cancel",
};

function WorkOrderDetailPage() {
  const { orgSlug, workOrderId } = Route.useParams();
  const { membership } = Route.useRouteContext();
  const orgId = membership.organizationId;
  const query = useQuery(workOrderQueryOptions(orgId, workOrderId));
  const qc = useQueryClient();

  const transition = useMutation({
    mutationFn: (command: WorkOrderCommand) => transitionWorkOrder(orgId, workOrderId, command),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: orgKeys.workOrder(orgId, workOrderId) });
      await qc.invalidateQueries({ queryKey: orgKeys.workOrders(orgId) });
    },
  });

  const wo = query.data;

  return (
    <div>
      <p className="mb-3 text-sm">
        <Link
          to="/o/$orgSlug/work-orders"
          params={{ orgSlug }}
          className="text-accent underline-offset-2 hover:underline"
        >
          ← Work orders
        </Link>
      </p>
      {query.isLoading && <p className="text-sm text-text-secondary">Loading…</p>}
      {query.isError && (
        <p className="text-sm text-danger" role="alert">
          Could not load work order.
        </p>
      )}
      {wo && (
        <>
          <PageHeader
            title={`WO-${wo.number} · ${wo.title}`}
            description="Only valid lifecycle actions are shown."
            actions={<StatusBadge status={wo.status as WorkOrderStatus} />}
          />
          <dl className="mb-6 grid gap-3 text-sm sm:grid-cols-2">
            <div>
              <dt className="text-text-secondary">Priority</dt>
              <dd className="capitalize text-text-primary">{wo.priority}</dd>
            </div>
            <div>
              <dt className="text-text-secondary">Version</dt>
              <dd className="font-mono text-text-primary">{wo.version}</dd>
            </div>
            {wo.description ? (
              <div className="sm:col-span-2">
                <dt className="text-text-secondary">Description</dt>
                <dd className="text-text-primary">{wo.description}</dd>
              </div>
            ) : null}
          </dl>
          <div className="flex flex-wrap gap-2">
            {wo.allowedCommands.map((cmd) => (
              <Button
                key={cmd}
                size="sm"
                variant={cmd === "cancel" ? "ghost" : "primary"}
                disabled={transition.isPending}
                onClick={() => transition.mutate(cmd)}
              >
                {COMMAND_LABELS[cmd]}
              </Button>
            ))}
            {wo.allowedCommands.length === 0 && (
              <p className="text-sm text-text-secondary">
                No further transitions from this status.
              </p>
            )}
          </div>
          {transition.isError && (
            <p className="mt-3 text-sm text-danger" role="alert">
              Transition failed. Refresh and try again.
            </p>
          )}
        </>
      )}
    </div>
  );
}
