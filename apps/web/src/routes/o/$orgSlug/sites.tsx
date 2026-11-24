import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { MapPinIcon } from "lucide-react";
import { EmptyState } from "@/components/empty-state";
import { PageHeader } from "@/components/page-header";
import { sitesQueryOptions } from "@/features/org/api";

export const Route = createFileRoute("/o/$orgSlug/sites")({
  component: SitesPage,
});

function SitesPage() {
  const { membership } = Route.useRouteContext();
  const query = useQuery(sitesQueryOptions(membership.organizationId));

  return (
    <div>
      <PageHeader title="Sites" description="Physical customer locations and timezones." />
      {query.isLoading && <p className="text-sm text-text-secondary">Loading…</p>}
      {query.isError && (
        <p className="text-sm text-danger" role="alert">
          Could not load sites.
        </p>
      )}
      {query.data && query.data.items.length === 0 && (
        <EmptyState
          icon={MapPinIcon}
          title="No sites yet"
          description="Sites belong to customers and host assets and work."
        />
      )}
      {query.data && query.data.items.length > 0 && (
        <div className="overflow-x-auto rounded-lg border border-border">
          <table className="w-full min-w-[36rem] text-left text-sm">
            <thead className="border-b border-border bg-surface-2 text-text-secondary">
              <tr>
                <th className="px-4 py-2.5 font-medium">Name</th>
                <th className="px-4 py-2.5 font-medium">Timezone</th>
              </tr>
            </thead>
            <tbody>
              {query.data.items.map((s) => (
                <tr key={s.id} className="border-b border-border last:border-0">
                  <td className="px-4 py-2.5 font-medium text-text-primary">{s.name}</td>
                  <td className="px-4 py-2.5 text-text-secondary">{s.timezone}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
