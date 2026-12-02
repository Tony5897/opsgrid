import {
  ActivityIcon,
  BoxIcon,
  Building2Icon,
  CalendarRangeIcon,
  ClipboardListIcon,
  FileBarChartIcon,
  LayoutDashboardIcon,
  type LucideIcon,
  MapPinIcon,
  RadioTowerIcon,
  ScrollTextIcon,
  SettingsIcon,
  UsersIcon,
} from "lucide-react";

export type NavPath =
  | "/o/$orgSlug"
  | "/o/$orgSlug/dispatch"
  | "/o/$orgSlug/schedule"
  | "/o/$orgSlug/work-orders"
  | "/o/$orgSlug/customers"
  | "/o/$orgSlug/sites"
  | "/o/$orgSlug/assets"
  | "/o/$orgSlug/reports"
  | "/o/$orgSlug/audit"
  | "/o/$orgSlug/team"
  | "/o/$orgSlug/settings"
  | "/o/$orgSlug/platform";

export interface NavItem {
  /** Typed route path; $orgSlug is filled from the current route. */
  to: NavPath;
  label: string;
  icon: LucideIcon;
  summary: string;
  /** Not built yet: the route renders a "Coming soon" page. */
  comingSoon?: boolean;
  /** When set, hide unless the current membership includes this permission. */
  permission?: string;
}

export interface NavSection {
  label: string;
  items: NavItem[];
}

export const NAV: NavSection[] = [
  {
    label: "Operations",
    items: [
      {
        to: "/o/$orgSlug",
        label: "Overview",
        icon: LayoutDashboardIcon,
        summary: "Recent work and activity for this organization.",
      },
      {
        to: "/o/$orgSlug/dispatch",
        label: "Dispatch",
        icon: RadioTowerIcon,
        summary:
          "Live board: drag unassigned work onto technician lanes, with database-enforced conflict prevention.",
        comingSoon: true,
        permission: "schedule.read",
      },
      {
        to: "/o/$orgSlug/schedule",
        label: "Schedule",
        icon: CalendarRangeIcon,
        summary: "Week view of every technician's assignments in each location's timezone.",
        comingSoon: true,
        permission: "schedule.read",
      },
      {
        to: "/o/$orgSlug/work-orders",
        label: "Work orders",
        icon: ClipboardListIcon,
        summary: "Every job across customers and sites, with its lifecycle status.",
        permission: "work_order.read",
      },
    ],
  },
  {
    label: "Records",
    items: [
      {
        to: "/o/$orgSlug/customers",
        label: "Customers",
        icon: Building2Icon,
        summary: "Customer companies and their contacts.",
        permission: "customer.read",
      },
      {
        to: "/o/$orgSlug/sites",
        label: "Sites",
        icon: MapPinIcon,
        summary: "Physical customer locations, each with its own timezone.",
        permission: "customer.read",
      },
      {
        to: "/o/$orgSlug/assets",
        label: "Assets",
        icon: BoxIcon,
        summary: "Equipment installed at customer sites.",
        permission: "asset.read",
      },
    ],
  },
  {
    label: "Insight",
    items: [
      {
        to: "/o/$orgSlug/reports",
        label: "Reports",
        icon: FileBarChartIcon,
        summary: "Asynchronous CSV and PDF exports delivered when ready.",
        comingSoon: true,
        permission: "report.read",
      },
      {
        to: "/o/$orgSlug/audit",
        label: "Audit log",
        icon: ScrollTextIcon,
        summary:
          "Append-only record of every sensitive change: who, what, when and the request that did it.",
        permission: "audit.read",
      },
    ],
  },
  {
    label: "Administration",
    items: [
      {
        to: "/o/$orgSlug/team",
        label: "Team",
        icon: UsersIcon,
        summary: "Members, roles and the permission matrix.",
        comingSoon: true,
        permission: "member.read",
      },
      {
        to: "/o/$orgSlug/settings",
        label: "Settings",
        icon: SettingsIcon,
        summary: "Organization profile, locations and preferences.",
        comingSoon: true,
        permission: "organization.read",
      },
      {
        to: "/o/$orgSlug/platform",
        label: "Platform health",
        icon: ActivityIcon,
        summary: "Queues, outbox lag, dead letters and realtime connections.",
        permission: "platform.operate",
        comingSoon: true,
      },
    ],
  },
];

export const ALL_NAV_ITEMS: NavItem[] = NAV.flatMap((s) => s.items);

/** Filter nav sections by the caller's permission strings for the active org. */
export function filterNav(permissions: readonly string[]): NavSection[] {
  const allow = new Set(permissions);
  return NAV.map((section) => ({
    ...section,
    items: section.items.filter((item) => !item.permission || allow.has(item.permission)),
  })).filter((section) => section.items.length > 0);
}
