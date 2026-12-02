import type { MeMembership } from "@opsgrid/api-client";
import { type ReactNode, useState } from "react";
import { useRouteFocus } from "@/lib/use-route-focus";
import { CommandPalette } from "./command-palette";
import { Sidebar } from "./sidebar";
import { Topbar } from "./topbar";

export function AppShell({
  orgSlug,
  membership,
  memberships,
  displayName,
  children,
}: {
  orgSlug: string;
  membership: MeMembership;
  memberships: MeMembership[];
  displayName: string;
  children: ReactNode;
}) {
  useRouteFocus();
  const [paletteOpen, setPaletteOpen] = useState(false);
  return (
    <div className="flex min-h-dvh bg-canvas">
      <a href="#main-content" className="skip-link">
        Skip to main content
      </a>
      <Sidebar orgSlug={orgSlug} permissions={membership.permissions} />
      <div className="flex min-w-0 flex-1 flex-col">
        <Topbar
          orgSlug={orgSlug}
          memberships={memberships}
          displayName={displayName}
          onOpenPalette={() => setPaletteOpen(true)}
        />
        <main
          id="main-content"
          tabIndex={-1}
          className="flex-1 px-4 py-6 outline-none sm:px-6 lg:px-8"
        >
          <div className="mx-auto w-full max-w-7xl">{children}</div>
        </main>
      </div>
      <CommandPalette
        orgSlug={orgSlug}
        permissions={membership.permissions}
        open={paletteOpen}
        onOpenChange={setPaletteOpen}
      />
    </div>
  );
}
