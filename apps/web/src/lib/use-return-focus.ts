import { useEffect, useRef } from "react";

/**
 * Returns a ref for the control that opened an inline panel. When `open`
 * goes from true to false, focus moves back to that control instead of
 * dropping to <body> with the panel that held it.
 */
export function useReturnFocus<T extends HTMLElement>(open: boolean) {
  const ref = useRef<T>(null);
  const wasOpen = useRef(open);
  useEffect(() => {
    if (wasOpen.current && !open) ref.current?.focus();
    wasOpen.current = open;
  }, [open]);
  return ref;
}
