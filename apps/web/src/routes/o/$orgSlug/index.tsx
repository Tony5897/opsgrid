import { useQuery } from "@tanstack/react-query";
import { createFileRoute, Link } from "@tanstack/react-router";
import { ArrowRightIcon, ClipboardListIcon, ScrollTextIcon } from "lucide-react";
import type { ReactNode } from "react";
import { EmptyState } from "@/components/empty-state";
import { PageHeader } from "@/components/page-header";
import { QueryFeedback } from "@/components/query-feedback";
import { filterNav } from "@/components/shell/nav";
import { StatusBadge } from "@/components/status-badge";
import { actionLabel, actorLabel, entityLabel } from "@/features/audit/format";
import { auditQueryOptions, can, workOrdersQueryOptions } from "@/features/org/api";

export const Route = createFileRoute("/o/$orgSlug/")({
  component: OverviewPage,
});

const TERMINAL = new Set(["completed", "cancelled"]);

function OverviewPage() {
  const { orgSlug } = Route.useParams();
  const { membership, me } = Route.useRouteContext();
  const canReadWork = can(membership.permissions, "work_order.read");
  const canReadAudit = can(membership.permissions, "audit.read");
  const shortcuts = filterNav(membership.permissions)
    .flatMap((s) => s.items)
    .filter((i) => !i.comingSoon && i.to !== "/o/$orgSlug");
  const firstName = me.user.displayName.split(" ")[0];

  return (
    <div className="space-y-6">
      <PageHeader
        title="Overview"
        description={`${firstName ? `Welcome back, ${firstName}. ` : ""}Here's what's happening at ${membership.name}.`}
      />

      {canReadWork && <OpenWork orgId={membership.organizationId} orgSlug={orgSlug} />}
      {canReadAudit && (
        <RecentActivity orgId={membership.organizationId} orgSlug={orgSlug} userId={me.user.id} />
      )}

      {shortcuts.length > 0 ? (
        <Panel title="Go to">
          <ul className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
            {shortcuts.map((item) => {
              const Icon = item.icon;
              return (
                <li key={item.to}>
                  <Link
                    to={item.to}
                    params={{ orgSlug }}
                    className="flex h-full items-start gap-3 rounded-md border border-border p-3 transition-colors hover:bg-surface-2"
                  >
                    <Icon aria-hidden className="mt-0.5 size-4 shrink-0 text-text-secondary" />
                    <span className="space-y-0.5">
                      <span className="block text-sm font-medium text-text-primary">
                        {item.label}
                      </span>
                      <span className="block text-xs text-text-secondary">{item.summary}</span>
                    </span>
                  </Link>
                </li>
              );
            })}
          </ul>
        </Panel>
      ) : (
        <EmptyState
          icon={ClipboardListIcon}
          title="Your assigned work will show up here"
          description="Technician views of assigned jobs are coming soon."
        />
      )}
    </div>
  );
}

function Panel({
  title,
  action,
  children,
}: {
  title: string;
  action?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section className="rounded-lg border border-border bg-surface-1">
      <div className="flex items-center justify-between gap-2 border-b border-border px-4 py-3">
        <h2 className="text-sm font-semibold text-text-primary">{title}</h2>
        {action}
      </div>
      <div className="p-4">{children}</div>
    </section>
  );
}

function ViewAll({
  to,
  orgSlug,
  label,
}: {
  to: "/o/$orgSlug/work-orders" | "/o/$orgSlug/audit";
  orgSlug: string;
  label: string;
}) {
  return (
    <Link
      to={to}
      params={{ orgSlug }}
      className="inline-flex items-center gap-1 text-sm text-accent underline-offset-2 hover:underline"
    >
      {label}
      <ArrowRightIcon aria-hidden className="size-3.5" />
    </Link>
  );
}

function OpenWork({ orgId, orgSlug }: { orgId: string; orgSlug: string }) {
  const query = useQuery(workOrdersQueryOptions(orgId));
  const open = (query.data?.items ?? []).filter((wo) => !TERMINAL.has(wo.status));
  return (
    <Panel
      title="Open work orders"
      action={<ViewAll to="/o/$orgSlug/work-orders" orgSlug={orgSlug} label="All work orders" />}
    >
      <QueryFeedback query={query} noun="work orders" />
      {query.data && open.length === 0 && (
        <p className="text-sm text-text-secondary">Nothing open right now.</p>
      )}
      {open.length > 0 && (
        <ul className="divide-y divide-border">
          {open.slice(0, 5).map((wo) => (
            <li key={wo.id} className="flex items-center gap-3 py-2 first:pt-0 last:pb-0">
              <Link
                to="/o/$orgSlug/work-orders/$workOrderId"
                params={{ orgSlug, workOrderId: wo.id }}
                className="font-mono text-sm text-accent underline-offset-2 hover:underline"
              >
                WO-{wo.number}
              </Link>
              <span className="min-w-0 flex-1 truncate text-sm text-text-primary">{wo.title}</span>
              <StatusBadge status={wo.status} />
            </li>
          ))}
        </ul>
      )}
    </Panel>
  );
}

function RecentActivity({
  orgId,
  orgSlug,
  userId,
}: {
  orgId: string;
  orgSlug: string;
  userId: string;
}) {
  const query = useQuery(auditQueryOptions(orgId));
  const items = query.data?.items.slice(0, 5) ?? [];
  return (
    <Panel
      title="Recent activity"
      action={<ViewAll to="/o/$orgSlug/audit" orgSlug={orgSlug} label="Audit log" />}
    >
      <QueryFeedback query={query} noun="recent activity" />
      {query.data && items.length === 0 && (
        <p className="text-sm text-text-secondary">No changes recorded yet.</p>
      )}
      {items.length > 0 && (
        <ul className="divide-y divide-border">
          {items.map((e) => (
            <li key={e.id} className="flex items-center gap-3 py-2 text-sm first:pt-0 last:pb-0">
              <ScrollTextIcon aria-hidden className="size-4 shrink-0 text-text-subtle" />
              <span className="min-w-0 flex-1 truncate text-text-primary">
                {entityLabel(e.entityType)} {actionLabel(e.action).toLowerCase()}
                <span className="text-text-secondary"> · {actorLabel(e, userId)}</span>
              </span>
              <time dateTime={e.createdAt} className="shrink-0 text-xs text-text-secondary">
                {new Date(e.createdAt).toLocaleString()}
              </time>
            </li>
          ))}
        </ul>
      )}
    </Panel>
  );
}
