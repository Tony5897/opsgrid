import { ApiError, loginUrl, type Me } from "@opsgrid/api-client";
import { createFileRoute, notFound, Outlet, redirect } from "@tanstack/react-router";
import { AppShell } from "@/components/shell/app-shell";
import { Skeleton } from "@/components/ui/skeleton";
import { meQueryOptions } from "@/features/auth/me";

const SLUG = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;

export const Route = createFileRoute("/o/$orgSlug")({
  beforeLoad: async ({ params, context, location }) => {
    if (!SLUG.test(params.orgSlug) || params.orgSlug.length > 63) throw notFound();
    let me: Me;
    try {
      me = await context.queryClient.ensureQueryData(meQueryOptions({ redirectOnAuth: false }));
    } catch (err) {
      // Signed out (or session expired): go straight to sign-in and come back
      // here afterwards, instead of flashing an error page first.
      if (err instanceof ApiError && err.code === "AUTHENTICATION_REQUIRED") {
        throw redirect({ href: loginUrl(location.href), reloadDocument: true });
      }
      throw err;
    }
    const membership = me.memberships.find((m) => m.slug === params.orgSlug);
    if (!membership) throw notFound();
    return { membership, me };
  },
  pendingComponent: OrgPending,
  component: OrgLayout,
});

function OrgPending() {
  return (
    <div className="flex min-h-dvh bg-canvas">
      <span className="sr-only" role="status">
        Loading OpsGrid…
      </span>
      <div className="hidden w-sidebar shrink-0 border-r border-border bg-surface-1 p-4 md:block">
        <Skeleton className="mb-6 h-7 w-28" />
        {Array.from({ length: 8 }, (_, i) => (
          // biome-ignore lint/suspicious/noArrayIndexKey: static placeholder rows
          <Skeleton key={i} className="mb-2 h-6 w-full" />
        ))}
      </div>
      <div className="flex-1 p-8">
        <Skeleton className="mb-3 h-7 w-48" />
        <Skeleton className="mb-8 h-4 w-80" />
        <Skeleton className="h-48 w-full" />
      </div>
    </div>
  );
}

function OrgLayout() {
  const { orgSlug } = Route.useParams();
  const { membership, me } = Route.useRouteContext();
  return (
    <AppShell
      orgSlug={orgSlug}
      membership={membership}
      memberships={me.memberships}
      displayName={me.user.displayName || me.user.email || "Account"}
    >
      <Outlet />
    </AppShell>
  );
}
