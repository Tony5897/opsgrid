import type { QueryClient } from "@tanstack/react-query";
import {
  createRootRouteWithContext,
  type ErrorComponentProps,
  Link,
  Outlet,
  useRouter,
} from "@tanstack/react-router";
import { CompassIcon, TriangleAlertIcon } from "lucide-react";
import { lazy, Suspense, useEffect } from "react";
import { EmptyState } from "@/components/empty-state";
import { Button } from "@/components/ui/button";

export interface RouterContext {
  queryClient: QueryClient;
}

// Devtools are code-split and only ever loaded in development.
const Devtools = import.meta.env.DEV
  ? lazy(() => import("@/app/devtools").then((m) => ({ default: m.Devtools })))
  : () => null;

export const Route = createRootRouteWithContext<RouterContext>()({
  component: RootLayout,
  notFoundComponent: NotFound,
  errorComponent: RootError,
});

function RootLayout() {
  return (
    <>
      <Outlet />
      <Suspense>
        <Devtools />
      </Suspense>
    </>
  );
}

function NotFound() {
  useEffect(() => {
    document.title = "Page not found · OpsGrid";
  }, []);
  return (
    <main id="main-content" className="mx-auto max-w-xl px-6 py-24">
      <h1 className="sr-only">Page not found</h1>
      <EmptyState
        icon={CompassIcon}
        title="We couldn't find that page"
        description="The address may be mistyped, or you may not have access to it."
        action={
          <Button asChild variant="primary" size="sm">
            <Link to="/">Go to start</Link>
          </Button>
        }
      />
    </main>
  );
}

function RootError({ error, reset }: ErrorComponentProps) {
  const router = useRouter();
  useEffect(() => {
    document.title = "Something went wrong · OpsGrid";
  }, []);
  return (
    <main id="main-content" className="mx-auto max-w-xl px-6 py-24">
      <h1 className="sr-only">Something went wrong</h1>
      <EmptyState
        icon={TriangleAlertIcon}
        title="Something went wrong"
        description={
          import.meta.env.DEV && error instanceof Error
            ? error.message
            : "An unexpected error occurred. Try again, or reload the page."
        }
        action={
          <Button
            variant="primary"
            size="sm"
            onClick={() => {
              reset();
              void router.invalidate();
            }}
          >
            Try again
          </Button>
        }
      />
    </main>
  );
}
