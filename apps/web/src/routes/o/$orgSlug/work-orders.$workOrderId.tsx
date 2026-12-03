import { ApiError, type WorkOrderCommand } from "@opsgrid/api-client";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, Link } from "@tanstack/react-router";
import { ArrowLeftIcon } from "lucide-react";
import { AlertDialog } from "radix-ui";
import { useState } from "react";
import { PageHeader } from "@/components/page-header";
import { PriorityIndicator } from "@/components/priority-indicator";
import { isNotFound, QueryFeedback } from "@/components/query-feedback";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import {
  can,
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

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

function WorkOrderDetailPage() {
  const { workOrderId } = Route.useParams();
  // A malformed id can never exist; say so instead of asking the API.
  return UUID.test(workOrderId) ? (
    <WorkOrderDetail workOrderId={workOrderId} />
  ) : (
    <WorkOrderNotFound />
  );
}

function BackLink() {
  const { orgSlug } = Route.useParams();
  return (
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
  );
}

function WorkOrderNotFound() {
  return (
    <div>
      <BackLink />
      <PageHeader
        title="Work order not found"
        description="It may have been removed, or the link may be wrong."
      />
    </div>
  );
}

function transitionErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.code === "FORBIDDEN") return "Your role can't change this work order.";
    if (error.code === "INVALID_TRANSITION" || error.code === "VERSION_CONFLICT") {
      return "This work order changed since you opened it. The available actions are now up to date.";
    }
  }
  return "That action didn't go through. Please try again.";
}

function WorkOrderDetail({ workOrderId }: { workOrderId: string }) {
  const { membership } = Route.useRouteContext();
  const orgId = membership.organizationId;
  const canUpdate = can(membership.permissions, "work_order.update");
  const query = useQuery(workOrderQueryOptions(orgId, workOrderId));
  const customers = useQuery(customersQueryOptions(orgId));
  const sites = useQuery(sitesQueryOptions(orgId));
  const qc = useQueryClient();
  const [confirmCancel, setConfirmCancel] = useState(false);

  const transition = useMutation({
    mutationFn: (command: WorkOrderCommand) => transitionWorkOrder(orgId, workOrderId, command),
    onSuccess: (updated) => {
      qc.setQueryData(orgKeys.workOrder(orgId, workOrderId), updated);
    },
    // A rejected command usually means the work order moved on: refetch it so
    // the offered actions match its current state.
    onError: () => qc.invalidateQueries({ queryKey: orgKeys.workOrder(orgId, workOrderId) }),
    onSettled: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: orgKeys.workOrders(orgId), exact: true }),
        qc.invalidateQueries({ queryKey: orgKeys.audit(orgId) }),
      ]),
  });

  if (isNotFound(query.error)) return <WorkOrderNotFound />;

  const wo = query.data;
  if (!wo) {
    return (
      <div>
        <BackLink />
        <PageHeader title="Work order" />
        <QueryFeedback query={query} noun="this work order" />
      </div>
    );
  }

  const customerName = customers.data?.items.find((c) => c.id === wo.customerId)?.name;
  const siteName = sites.data?.items.find((s) => s.id === wo.siteId)?.name;

  function run(cmd: WorkOrderCommand) {
    if (cmd === "cancel") {
      setConfirmCancel(true);
      return;
    }
    transition.mutate(cmd);
  }

  return (
    <div>
      <BackLink />
      <QueryFeedback query={query} noun="this work order" />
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
        {wo.allowedCommands.length === 0 ? (
          <p className="text-sm text-text-secondary">
            This work order is {STATUS_META[wo.status].label.toLowerCase()}; no further actions are
            available.
          </p>
        ) : canUpdate ? (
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
          </div>
        ) : (
          <p className="text-sm text-text-secondary">
            You can view this work order, but your role can't change it.
          </p>
        )}
        {transition.isError && (
          <p className="mt-3 text-sm text-danger" role="alert">
            {transitionErrorMessage(transition.error)}
          </p>
        )}
      </section>

      <AlertDialog.Root open={confirmCancel} onOpenChange={setConfirmCancel}>
        <AlertDialog.Portal>
          <AlertDialog.Overlay className="fixed inset-0 z-50 bg-(--surface-overlay)" />
          <AlertDialog.Content className="fixed top-1/2 left-1/2 z-50 w-[calc(100%-2rem)] max-w-md -translate-x-1/2 -translate-y-1/2 rounded-lg border border-border bg-surface-1 p-5 shadow-xl outline-none">
            <AlertDialog.Title className="text-md font-semibold text-text-primary">
              Cancel WO-{wo.number}?
            </AlertDialog.Title>
            <AlertDialog.Description className="mt-2 text-sm text-text-secondary">
              A cancelled work order can't be reopened.
            </AlertDialog.Description>
            <div className="mt-5 flex justify-end gap-2">
              <AlertDialog.Cancel asChild>
                <Button size="sm" variant="secondary">
                  Keep work order
                </Button>
              </AlertDialog.Cancel>
              <AlertDialog.Action asChild>
                <Button size="sm" variant="danger" onClick={() => transition.mutate("cancel")}>
                  Cancel work order
                </Button>
              </AlertDialog.Action>
            </div>
          </AlertDialog.Content>
        </AlertDialog.Portal>
      </AlertDialog.Root>
    </div>
  );
}
