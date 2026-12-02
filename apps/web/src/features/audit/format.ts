import type { AuditEvent } from "@opsgrid/api-client";

const ENTITY_LABELS: Record<string, string> = {
  customer: "Customer",
  customer_contact: "Customer contact",
  site: "Site",
  asset: "Asset",
  work_order: "Work order",
  work_order_note: "Work order note",
};

const ACTION_LABELS: Record<string, string> = {
  create: "Created",
  update: "Updated",
  delete: "Deleted",
  schedule: "Scheduled",
  unschedule: "Unscheduled",
  dispatch: "Dispatched",
  start: "Started",
  block: "Blocked",
  resume: "Resumed",
  complete: "Completed",
  cancel: "Cancelled",
};

function sentenceCase(raw: string): string {
  const words = raw.replaceAll("_", " ").trim();
  return words.charAt(0).toUpperCase() + words.slice(1);
}

export function entityLabel(entityType: string): string {
  return ENTITY_LABELS[entityType] ?? sentenceCase(entityType);
}

export function actionLabel(action: string): string {
  return ACTION_LABELS[action] ?? sentenceCase(action);
}

/** "You" for the signed-in user, otherwise a neutral description. */
export function actorLabel(event: AuditEvent, currentUserId: string): string {
  if (!event.actorUserId) return "System";
  return event.actorUserId === currentUserId ? "You" : "Another member";
}
