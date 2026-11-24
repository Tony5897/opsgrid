import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { ScrollTextIcon } from "lucide-react";
import { EmptyState } from "@/components/empty-state";
import { PageHeader } from "@/components/page-header";
import { auditQueryOptions } from "@/features/org/api";

export const Route = createFileRoute("/o/$orgSlug/audit")({
  component: AuditPage,
});

function AuditPage() {
  const { membership } = Route.useRouteContext();
  const query = useQuery(auditQueryOptions(membership.organizationId));

  return (
    <div>
      <PageHeader
        title="Audit log"
        description="Append-only record of sensitive changes in this organization."
      />
      {query.isLoading && <p className="text-sm text-text-secondary">Loading…</p>}
      {query.isError && (
        <p className="text-sm text-danger" role="alert">
          Could not load audit events. You may need audit.read permission.
        </p>
      )}
      {query.data && query.data.items.length === 0 && (
        <EmptyState
          icon={ScrollTextIcon}
          title="No audit events yet"
          description="Mutations that change customers, sites, assets or work orders will appear here."
        />
      )}
      {query.data && query.data.items.length > 0 && (
        <div className="overflow-x-auto rounded-lg border border-border">
          <table className="w-full min-w-[44rem] text-left text-sm">
            <thead className="border-b border-border bg-surface-2 text-text-secondary">
              <tr>
                <th className="px-4 py-2.5 font-medium">When</th>
                <th className="px-4 py-2.5 font-medium">Entity</th>
                <th className="px-4 py-2.5 font-medium">Action</th>
                <th className="px-4 py-2.5 font-medium">Request</th>
              </tr>
            </thead>
            <tbody>
              {query.data.items.map((e) => (
                <tr key={e.id} className="border-b border-border last:border-0">
                  <td className="px-4 py-2.5 whitespace-nowrap text-text-secondary">
                    {new Date(e.createdAt).toLocaleString()}
                  </td>
                  <td className="px-4 py-2.5 text-text-primary">
                    {e.entityType}{" "}
                    <span className="font-mono text-xs text-text-secondary">
                      {e.entityId.slice(0, 8)}
                    </span>
                  </td>
                  <td className="px-4 py-2.5 text-text-primary">{e.action}</td>
                  <td className="px-4 py-2.5 font-mono text-xs text-text-secondary">
                    {e.requestId ?? "—"}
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
