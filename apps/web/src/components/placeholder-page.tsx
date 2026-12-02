import { ALL_NAV_ITEMS, type NavPath } from "@/components/shell/nav";
import { EmptyState } from "./empty-state";
import { PageHeader } from "./page-header";

/** Honest placeholder for an area that is designed but not built yet. */
export function PlaceholderPage({ path }: { path: NavPath }) {
  const item = ALL_NAV_ITEMS.find((i) => i.to === path);
  if (!item) throw new Error(`no nav item for ${path}`);
  return (
    <>
      <PageHeader title={item.label} description={item.summary} />
      <EmptyState
        icon={item.icon}
        title="Coming soon"
        description="This area is designed and on the roadmap, but not built yet."
      />
    </>
  );
}
