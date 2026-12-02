import type { MeMembership } from "@opsgrid/api-client";
import { SearchIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Kbd } from "@/components/ui/kbd";
import { Tooltip } from "@/components/ui/tooltip";
import { useOnlineStatus } from "@/lib/use-online-status";
import { isApplePlatform } from "./command-palette";
import { ConnectionStatus } from "./connection-status";
import { MobileNav } from "./mobile-nav";
import { OrgSwitcher } from "./org-switcher";
import { UserMenu } from "./user-menu";

export function Topbar({
  orgSlug,
  memberships,
  displayName,
  onOpenPalette,
}: {
  orgSlug: string;
  memberships: MeMembership[];
  displayName: string;
  onOpenPalette?: () => void;
}) {
  const online = useOnlineStatus();
  const apple = isApplePlatform();
  const modKey = apple ? "⌘" : "Ctrl";
  const permissions = memberships.find((m) => m.slug === orgSlug)?.permissions ?? [];
  return (
    <header className="sticky top-0 z-30 flex h-topbar shrink-0 items-center gap-2 border-b border-border bg-surface-1/90 px-3 backdrop-blur supports-[backdrop-filter]:bg-surface-1/75 sm:px-4">
      <MobileNav orgSlug={orgSlug} permissions={permissions} />
      <div className="flex min-w-0 items-center gap-2">
        <OrgSwitcher orgSlug={orgSlug} memberships={memberships} />
      </div>

      <div className="ml-auto flex items-center gap-1 sm:gap-2">
        <Tooltip content={`Go to a page (${modKey}K)`}>
          <Button
            variant="secondary"
            size="sm"
            className="w-9 px-0 text-text-secondary sm:w-56 sm:justify-start sm:px-3"
            aria-label="Go to a page"
            aria-keyshortcuts={apple ? "Meta+K" : "Control+K"}
            onClick={onOpenPalette}
          >
            <SearchIcon aria-hidden />
            <span className="hidden sm:inline">Go to a page…</span>
            <span aria-hidden className="ml-auto hidden gap-0.5 sm:flex">
              <Kbd>{modKey}</Kbd>
              <Kbd>K</Kbd>
            </span>
          </Button>
        </Tooltip>
        <ConnectionStatus state={online ? "connected" : "offline"} />
        <UserMenu displayName={displayName} />
      </div>
    </header>
  );
}
