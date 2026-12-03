import { useNavigate } from "@tanstack/react-router";
import { CornerDownLeftIcon, SearchIcon } from "lucide-react";
import { Dialog } from "radix-ui";
import { type KeyboardEvent, useEffect, useId, useMemo, useState } from "react";
import { cn } from "@/lib/utils";
import { filterNav, type NavItem } from "./nav";

/** True on Apple platforms, where the shortcut modifier is ⌘ rather than Ctrl. */
export function isApplePlatform(): boolean {
  if (typeof navigator === "undefined") return false;
  const platform =
    (navigator as Navigator & { userAgentData?: { platform?: string } }).userAgentData?.platform ??
    navigator.platform;
  return /mac|iphone|ipad|ipod/i.test(platform);
}

/**
 * Pages matching the query, best first: title prefix, then title substring,
 * then description. An empty query lists every page in navigation order.
 */
export function rankItems(items: readonly NavItem[], query: string): NavItem[] {
  const needle = query.trim().toLowerCase();
  if (!needle) return [...items];
  const score = (item: NavItem): number => {
    const label = item.label.toLowerCase();
    if (label.startsWith(needle)) return 0;
    if (label.includes(needle)) return 1;
    if (item.summary.toLowerCase().includes(needle)) return 2;
    return -1;
  };
  return items
    .map((item, order) => ({ item, order, rank: score(item) }))
    .filter((r) => r.rank >= 0)
    .sort((a, b) => a.rank - b.rank || a.order - b.order)
    .map((r) => r.item);
}

/**
 * ⌘K / Ctrl+K page jumper. A Radix dialog supplies the focus trap, Escape and
 * focus return; the input is a combobox driving a listbox with ↑/↓/Enter.
 */
export function CommandPalette({
  orgSlug,
  permissions,
  open,
  onOpenChange,
}: {
  orgSlug: string;
  permissions: readonly string[];
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const [q, setQ] = useState("");
  const [active, setActive] = useState(0);
  const navigate = useNavigate();
  const listId = useId();

  useEffect(() => {
    const apple = isApplePlatform();
    const onKey = (e: globalThis.KeyboardEvent) => {
      if (e.isComposing || e.repeat || e.shiftKey || e.altKey) return;
      // ⌘K on Apple platforms (Ctrl+K edits text there), Ctrl+K elsewhere.
      const mod = apple ? e.metaKey && !e.ctrlKey : e.ctrlKey && !e.metaKey;
      if (mod && e.key.toLowerCase() === "k") {
        e.preventDefault();
        if (open) {
          setQ("");
          setActive(0);
        }
        onOpenChange(!open);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onOpenChange, open]);

  const items = useMemo(() => filterNav(permissions).flatMap((s) => s.items), [permissions]);
  const filtered = rankItems(items, q);
  const activeIndex = Math.min(active, Math.max(filtered.length - 1, 0));

  // Keep the keyboard-selected option visible when the list scrolls.
  useEffect(() => {
    if (!open) return;
    document.getElementById(`${listId}-opt-${activeIndex}`)?.scrollIntoView({ block: "nearest" });
  }, [open, activeIndex, listId]);

  function setOpen(next: boolean) {
    if (!next) {
      setQ("");
      setActive(0);
    }
    onOpenChange(next);
  }

  function go(item: NavItem | undefined) {
    if (!item) return;
    setOpen(false);
    void navigate({ to: item.to, params: { orgSlug } });
  }

  function onInputKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === "ArrowDown") {
      e.preventDefault();
      setActive((activeIndex + 1) % Math.max(filtered.length, 1));
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      setActive((activeIndex - 1 + filtered.length) % Math.max(filtered.length, 1));
    } else if (e.key === "Home") {
      e.preventDefault();
      setActive(0);
    } else if (e.key === "End") {
      e.preventDefault();
      setActive(Math.max(filtered.length - 1, 0));
    } else if (e.key === "Enter" && !e.nativeEvent.isComposing) {
      e.preventDefault();
      go(filtered[activeIndex]);
    }
  }

  const optionId = (i: number) => `${listId}-opt-${i}`;

  return (
    <Dialog.Root open={open} onOpenChange={setOpen}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-50 bg-(--surface-overlay) data-[state=open]:animate-in data-[state=open]:fade-in-0" />
        <Dialog.Content
          className="fixed top-[15vh] left-1/2 z-50 w-[calc(100%-2rem)] max-w-lg -translate-x-1/2 overflow-hidden rounded-lg border border-border bg-surface-1 shadow-xl outline-none data-[state=open]:animate-in data-[state=open]:fade-in-0 data-[state=open]:zoom-in-95"
          aria-describedby={undefined}
        >
          <Dialog.Title className="sr-only">Go to page</Dialog.Title>
          <div className="flex items-center gap-2 border-b border-border px-4">
            <SearchIcon aria-hidden className="size-4 shrink-0 text-text-secondary" />
            <input
              value={q}
              onChange={(e) => {
                setQ(e.target.value);
                setActive(0);
              }}
              onKeyDown={onInputKeyDown}
              placeholder="Go to a page…"
              aria-label="Go to a page"
              role="combobox"
              aria-expanded="true"
              aria-controls={listId}
              aria-autocomplete="list"
              aria-activedescendant={filtered.length > 0 ? optionId(activeIndex) : undefined}
              className="h-12 w-full bg-transparent text-sm text-text-primary outline-none placeholder:text-text-secondary"
            />
          </div>
          <div
            id={listId}
            role="listbox"
            aria-label="Pages"
            className={cn("max-h-80 overflow-auto", filtered.length > 0 && "p-2")}
          >
            {filtered.map((item, i) => {
              const Icon = item.icon;
              const selected = i === activeIndex;
              return (
                // Keyboard interaction lives on the combobox input
                // (aria-activedescendant), so options are not tab stops.
                // biome-ignore lint/a11y/useKeyWithClickEvents: see above
                <div
                  key={item.to}
                  id={optionId(i)}
                  role="option"
                  tabIndex={-1}
                  aria-selected={selected}
                  onMouseMove={() => setActive(i)}
                  onClick={() => go(item)}
                  className={cn(
                    "flex cursor-pointer items-center gap-3 rounded-md px-3 py-2 text-sm text-text-primary",
                    selected && "bg-accent-subtle text-accent-subtle-fg",
                  )}
                >
                  <Icon aria-hidden className="size-4 shrink-0 text-text-secondary" />
                  <span className="flex-1 truncate">{item.label}</span>
                  {item.comingSoon && (
                    <>
                      <span
                        aria-hidden
                        className="text-[10px] font-medium tracking-wide text-text-secondary uppercase"
                      >
                        Soon
                      </span>
                      <span className="sr-only">(coming soon)</span>
                    </>
                  )}
                  {selected && (
                    <CornerDownLeftIcon aria-hidden className="size-3.5 text-text-secondary" />
                  )}
                </div>
              );
            })}
          </div>
          <p role="status" className="text-center text-sm text-text-secondary empty:hidden">
            {filtered.length === 0 ? (
              <span className="block px-3 py-6">No pages match “{q.trim()}”</span>
            ) : null}
          </p>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
