import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { BoxIcon } from "lucide-react";
import { EmptyState } from "@/components/empty-state";
import { PageHeader } from "@/components/page-header";
import { assetsQueryOptions } from "@/features/org/api";

export const Route = createFileRoute("/o/$orgSlug/assets")({
  component: AssetsPage,
});

function AssetsPage() {
  const { membership } = Route.useRouteContext();
  const query = useQuery(assetsQueryOptions(membership.organizationId));

  return (
    <div>
      <PageHeader title="Assets" description="Equipment installed at customer sites." />
      {query.isLoading && <p className="text-sm text-text-secondary">Loading…</p>}
      {query.isError && (
        <p className="text-sm text-danger" role="alert">
          Could not load assets.
        </p>
      )}
      {query.data && query.data.items.length === 0 && (
        <EmptyState
          icon={BoxIcon}
          title="No assets yet"
          description="Assets track equipment history against sites and work orders."
        />
      )}
      {query.data && query.data.items.length > 0 && (
        <div className="overflow-x-auto rounded-lg border border-border">
          <table className="w-full min-w-[32rem] text-left text-sm">
            <thead className="border-b border-border bg-surface-2 text-text-secondary">
              <tr>
                <th className="px-4 py-2.5 font-medium">Name</th>
                <th className="px-4 py-2.5 font-medium">Status</th>
              </tr>
            </thead>
            <tbody>
              {query.data.items.map((a) => (
                <tr key={a.id} className="border-b border-border last:border-0">
                  <td className="px-4 py-2.5 font-medium text-text-primary">{a.name}</td>
                  <td className="px-4 py-2.5 capitalize text-text-secondary">{a.status}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
