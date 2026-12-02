import { ApiError, type Me, startLogin } from "@opsgrid/api-client";
import { useQuery } from "@tanstack/react-query";
import { createFileRoute, Link } from "@tanstack/react-router";
import { ArrowRightIcon } from "lucide-react";
import { useEffect, useState } from "react";
import { LandingBrandMark } from "@/components/landing-brand-mark";
import { Button } from "@/components/ui/button";
import { meQueryOptions } from "@/features/auth/me";

export const Route = createFileRoute("/")({
  // /auth/callback sends people here with ?authError=1 when sign-in fails.
  validateSearch: (search: Record<string, unknown>): { authError?: 1 } =>
    search.authError === 1 || search.authError === "1" ? { authError: 1 } : {},
  component: Landing,
});

function Landing() {
  const search = Route.useSearch();
  const navigate = Route.useNavigate();
  const [authError] = useState(search.authError === 1);
  const [reveal, setReveal] = useState<"ready" | "playing" | "finished">("ready");

  useEffect(() => {
    document.title = "OpsGrid — field service operations console";
  }, []);

  // Show the message once, then drop the flag so a reload or a shared link
  // doesn't repeat it.
  useEffect(() => {
    if (search.authError) void navigate({ search: {}, replace: true });
  }, [navigate, search.authError]);

  const me = useQuery({
    ...meQueryOptions({ redirectOnAuth: false }),
    retry: false,
  });
  const unauthorized =
    me.isError && me.error instanceof ApiError && me.error.code === "AUTHENTICATION_REQUIRED";

  useEffect(() => {
    if (reveal === "finished") return;
    if (!unauthorized) {
      if (reveal === "playing") setReveal("finished");
      return;
    }

    const motion = window.matchMedia("(prefers-reduced-motion: reduce)");
    if (motion.matches) {
      setReveal("finished");
      return;
    }

    const stopForReducedMotion = (event: MediaQueryListEvent) => {
      if (event.matches) setReveal("finished");
    };
    motion.addEventListener("change", stopForReducedMotion);
    if (reveal === "ready") setReveal("playing");
    return () => motion.removeEventListener("change", stopForReducedMotion);
  }, [reveal, unauthorized]);

  if (me.isPending) {
    return (
      <main
        id="main-content"
        className="flex min-h-dvh items-center justify-center bg-canvas px-4 py-16"
      >
        <p className="text-sm text-text-secondary">Loading…</p>
      </main>
    );
  }

  const authed = me.isSuccess;

  return (
    <main
      id="main-content"
      className="flex min-h-dvh items-center justify-center bg-canvas px-4 py-16"
    >
      <div className="w-full max-w-md space-y-8">
        <div className="space-y-3 text-center">
          <LandingBrandMark
            revealing={unauthorized && reveal === "playing"}
            onRevealEnd={() => setReveal("finished")}
          />
          <h1 className="text-2xl font-semibold tracking-tight">OpsGrid</h1>
          <p className="text-sm text-text-secondary">
            {authed
              ? `${signedInAs(me.data)} Choose an organization to continue.`
              : "Real-time field operations. Sign in with your organization account to open the console."}
          </p>
        </div>

        {authed ? <MembershipList me={me.data} /> : null}

        {!authed ? (
          <div className="flex flex-col items-center gap-3">
            {authError ? (
              <p className="text-sm text-danger" role="alert">
                We couldn't sign you in. Please try again.
              </p>
            ) : null}
            <Button variant="primary" size="md" onClick={() => startLogin("/")} type="button">
              Sign in
            </Button>
            {me.isError && !unauthorized ? (
              <p className="text-sm text-text-secondary">
                We can't reach OpsGrid right now. Please try again in a moment.
              </p>
            ) : null}
          </div>
        ) : null}
      </div>
    </main>
  );
}

function signedInAs(me: Me): string {
  const who = me.user.displayName || me.user.email;
  return who ? `Signed in as ${who}.` : "You're signed in.";
}

function MembershipList({ me }: { me: Me }) {
  if (me.memberships.length === 0) {
    return (
      <p className="rounded-lg border border-border bg-surface-1 px-4 py-3 text-sm text-text-secondary">
        You're signed in, but you aren't a member of any organization yet. Ask an organization admin
        to invite you.
      </p>
    );
  }
  return (
    <ul className="space-y-2">
      {me.memberships.map((org) => (
        <li key={org.organizationId}>
          <Link
            to="/o/$orgSlug"
            params={{ orgSlug: org.slug }}
            className="group flex items-center justify-between rounded-lg border border-border bg-surface-1 px-4 py-3 shadow-sm transition-colors hover:border-border-strong hover:bg-surface-2"
          >
            <span>
              <span className="block text-base font-medium">{org.name}</span>
              <span className="block text-sm text-text-secondary capitalize">{org.role}</span>
            </span>
            <ArrowRightIcon
              aria-hidden
              className="size-4 text-text-subtle transition-transform group-hover:translate-x-0.5"
            />
          </Link>
        </li>
      ))}
    </ul>
  );
}
