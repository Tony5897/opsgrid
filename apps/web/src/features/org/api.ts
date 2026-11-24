import {
  type AssetList,
  type AuditEventList,
  apiFetch,
  type CreateCustomer,
  type CreateWorkOrder,
  type Customer,
  type CustomerList,
  newIdempotencyKey,
  type SiteList,
  type WorkOrder,
  type WorkOrderCommand,
  type WorkOrderList,
} from "@opsgrid/api-client";
import { queryOptions } from "@tanstack/react-query";

export const orgKeys = {
  customers: (orgId: string) => ["org", orgId, "customers"] as const,
  sites: (orgId: string) => ["org", orgId, "sites"] as const,
  assets: (orgId: string) => ["org", orgId, "assets"] as const,
  workOrders: (orgId: string) => ["org", orgId, "work-orders"] as const,
  workOrder: (orgId: string, id: string) => ["org", orgId, "work-orders", id] as const,
  audit: (orgId: string) => ["org", orgId, "audit"] as const,
};

export function customersQueryOptions(orgId: string) {
  return queryOptions({
    queryKey: orgKeys.customers(orgId),
    queryFn: async (): Promise<CustomerList> => {
      const res = await apiFetch<CustomerList>(`/v1/organizations/${orgId}/customers?limit=50`);
      return res.data;
    },
  });
}

export function sitesQueryOptions(orgId: string) {
  return queryOptions({
    queryKey: orgKeys.sites(orgId),
    queryFn: async (): Promise<SiteList> => {
      const res = await apiFetch<SiteList>(`/v1/organizations/${orgId}/sites?limit=50`);
      return res.data;
    },
  });
}

export function assetsQueryOptions(orgId: string) {
  return queryOptions({
    queryKey: orgKeys.assets(orgId),
    queryFn: async (): Promise<AssetList> => {
      const res = await apiFetch<AssetList>(`/v1/organizations/${orgId}/assets?limit=50`);
      return res.data;
    },
  });
}

export function workOrdersQueryOptions(orgId: string) {
  return queryOptions({
    queryKey: orgKeys.workOrders(orgId),
    queryFn: async (): Promise<WorkOrderList> => {
      const res = await apiFetch<WorkOrderList>(`/v1/organizations/${orgId}/work-orders?limit=50`);
      return res.data;
    },
  });
}

export function auditQueryOptions(orgId: string) {
  return queryOptions({
    queryKey: orgKeys.audit(orgId),
    queryFn: async (): Promise<AuditEventList> => {
      const res = await apiFetch<AuditEventList>(
        `/v1/organizations/${orgId}/audit-events?limit=50`,
      );
      return res.data;
    },
  });
}

export async function createCustomer(orgId: string, body: CreateCustomer): Promise<Customer> {
  const res = await apiFetch<Customer>(`/v1/organizations/${orgId}/customers`, {
    method: "POST",
    json: body,
    idempotencyKey: newIdempotencyKey(),
  });
  return res.data;
}

export function workOrderQueryOptions(orgId: string, workOrderId: string) {
  return queryOptions({
    queryKey: orgKeys.workOrder(orgId, workOrderId),
    queryFn: async (): Promise<WorkOrder> => {
      const res = await apiFetch<WorkOrder>(
        `/v1/organizations/${orgId}/work-orders/${workOrderId}`,
      );
      return res.data;
    },
  });
}

export async function createWorkOrder(orgId: string, body: CreateWorkOrder): Promise<WorkOrder> {
  const res = await apiFetch<WorkOrder>(`/v1/organizations/${orgId}/work-orders`, {
    method: "POST",
    json: body,
    idempotencyKey: newIdempotencyKey(),
  });
  return res.data;
}

export async function transitionWorkOrder(
  orgId: string,
  workOrderId: string,
  command: WorkOrderCommand,
): Promise<WorkOrder> {
  const res = await apiFetch<WorkOrder>(
    `/v1/organizations/${orgId}/work-orders/${workOrderId}/${command}`,
    {
      method: "POST",
      idempotencyKey: newIdempotencyKey(),
    },
  );
  return res.data;
}

export function can(permissions: readonly string[], permission: string): boolean {
  return permissions.includes(permission);
}
