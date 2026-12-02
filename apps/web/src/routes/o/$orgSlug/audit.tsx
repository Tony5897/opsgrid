import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { ScrollTextIcon } from "lucide-react";
import { EmptyState } from "@/components/empty-state";
import { PageHeader } from "@/components/page-header";
import { QueryFeedback } from "@/components/query-feedback";
import { actionLabel, actorLabel, entityLabel } from "@/features/audit/format";
import { auditQueryOptions } from "@/features/org/api";

export const Route = createFileRoute("/o/$orgSlug/audit")({
  component: AuditPage,
});

function AuditPage() {
  const { membership, me } = Route.useRouteContext();
  const query = useQuery(auditQueryOptions(membership.organizationId));

  return (
    <div>
      <PageHeader
        title="Audit log"
        description="Append-only record of sensitive changes in this organization."
      />
      <QueryFeedback query={query} noun="audit events" />
      {query.data && query.data.items.length === 0 && (
        <EmptyState
          icon={ScrollTextIcon}
          title="No audit events yet"
          description="Changes to customers, sites, assets and work orders appear here, newest first."
        />
      )}
      {query.data && query.data.items.length > 0 && (
        <div className="overflow-x-auto rounded-lg border border-border">
          <table className="w-full min-w-[44rem] text-left text-sm">
            <thead className="border-b border-border bg-surface-2 text-text-secondary">
              <tr>
                <th className="px-4 py-2.5 font-medium">When</th>
                <th className="px-4 py-2.5 font-medium">Record</th>
                <th className="px-4 py-2.5 font-medium">Change</th>
                <th className="px-4 py-2.5 font-medium">By</th>
                <th className="px-4 py-2.5 font-medium">Request ID</th>
              </tr>
            </thead>
            <tbody>
              {query.data.items.map((e) => (
                <tr key={e.id} className="border-b border-border last:border-0">
                  <td className="px-4 py-2.5 whitespace-nowrap text-text-secondary">
                    {new Date(e.createdAt).toLocaleString()}
                  </td>
                  <td className="px-4 py-2.5 text-text-primary">
                    {entityLabel(e.entityType)}{" "}
                    <span className="font-mono text-xs text-text-secondary">
                      {e.entityId.slice(0, 8)}
                    </span>
                  </td>
                  <td className="px-4 py-2.5 text-text-primary">{actionLabel(e.action)}</td>
                  <td className="px-4 py-2.5 text-text-secondary">{actorLabel(e, me.user.id)}</td>
                  <td
                    className="px-4 py-2.5 font-mono text-xs text-text-secondary"
                    title={e.requestId ?? undefined}
                  >
                    {e.requestId ? e.requestId.slice(0, 12) : "—"}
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
