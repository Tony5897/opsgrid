import { useNavigate } from "@tanstack/react-router";
import {
  BoxIcon,
  Building2Icon,
  ClipboardListIcon,
  MapPinIcon,
  ScrollTextIcon,
} from "lucide-react";
import { useCallback, useEffect, useId, useState } from "react";
import { Button } from "@/components/ui/button";
import type { NavPath } from "./nav";

interface Command {
  label: string;
  to: NavPath;
  icon: typeof Building2Icon;
}

const COMMANDS: Command[] = [
  { label: "Customers", to: "/o/$orgSlug/customers", icon: Building2Icon },
  { label: "Work orders", to: "/o/$orgSlug/work-orders", icon: ClipboardListIcon },
  { label: "Sites", to: "/o/$orgSlug/sites", icon: MapPinIcon },
  { label: "Assets", to: "/o/$orgSlug/assets", icon: BoxIcon },
  { label: "Audit log", to: "/o/$orgSlug/audit", icon: ScrollTextIcon },
];

export function CommandPalette({
  orgSlug,
  open,
  onOpenChange,
}: {
  orgSlug: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const [q, setQ] = useState("");
  const navigate = useNavigate();
  const titleId = useId();

  useEffect(() => {
    if (!open) setQ("");
  }, [open]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        onOpenChange(!open);
      }
      if (e.key === "Escape" && open) onOpenChange(false);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onOpenChange, open]);

  const filtered = COMMANDS.filter((c) => c.label.toLowerCase().includes(q.trim().toLowerCase()));

  const go = useCallback(
    (to: NavPath) => {
      onOpenChange(false);
      void navigate({ to, params: { orgSlug } });
    },
    [navigate, onOpenChange, orgSlug],
  );

  if (!open) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-start justify-center px-4 pt-[15vh]">
      <button
        type="button"
        aria-label="Close command palette"
        className="absolute inset-0 bg-black/40"
        onClick={() => onOpenChange(false)}
      />
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        className="relative z-10 w-full max-w-lg overflow-hidden rounded-lg border border-border bg-surface-1 shadow-xl"
      >
        <h2 id={titleId} className="sr-only">
          Command palette
        </h2>
        <input
          value={q}
          onChange={(e) => setQ(e.target.value)}
          placeholder="Go to…"
          className="w-full border-b border-border bg-transparent px-4 py-3 text-sm text-text-primary outline-none placeholder:text-text-secondary"
        />
        <ul className="max-h-72 overflow-auto p-2">
          {filtered.length === 0 ? (
            <li className="px-3 py-6 text-center text-sm text-text-secondary">No matches</li>
          ) : (
            filtered.map((c) => {
              const Icon = c.icon;
              return (
                <li key={c.to}>
                  <Button
                    variant="ghost"
                    className="h-auto w-full justify-start gap-3 px-3 py-2"
                    onClick={() => go(c.to)}
                  >
                    <Icon aria-hidden className="size-4 text-text-secondary" />
                    {c.label}
                  </Button>
                </li>
              );
            })
          )}
        </ul>
      </div>
    </div>
  );
}
