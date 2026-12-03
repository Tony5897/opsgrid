import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { Building2Icon, PlusIcon } from "lucide-react";
import { useState } from "react";
import { EmptyState } from "@/components/empty-state";
import { PageHeader } from "@/components/page-header";
import { QueryFeedback } from "@/components/query-feedback";
import { Button } from "@/components/ui/button";
import { can, createCustomer, customersQueryOptions, orgKeys } from "@/features/org/api";
import { useReturnFocus } from "@/lib/use-return-focus";

export const Route = createFileRoute("/o/$orgSlug/customers")({
  component: CustomersPage,
});

function CustomersPage() {
  const { membership } = Route.useRouteContext();
  const orgId = membership.organizationId;
  const query = useQuery(customersQueryOptions(orgId));
  const canCreate = can(membership.permissions, "customer.create");
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const newButton = useReturnFocus<HTMLButtonElement>(open);
  const qc = useQueryClient();

  const create = useMutation({
    mutationFn: () => createCustomer(orgId, { name: name.trim() }),
    onSuccess: async () => {
      setName("");
      setOpen(false);
      await Promise.all([
        qc.invalidateQueries({ queryKey: orgKeys.customers(orgId) }),
        qc.invalidateQueries({ queryKey: orgKeys.audit(orgId) }),
      ]);
    },
  });

  return (
    <div>
      <PageHeader
        title="Customers"
        description="Companies you serve and their contacts."
        actions={
          canCreate && !open ? (
            <Button ref={newButton} variant="primary" size="sm" onClick={() => setOpen(true)}>
              <PlusIcon aria-hidden />
              New customer
            </Button>
          ) : undefined
        }
      />

      {open && (
        <div className="mb-6 rounded-lg border border-border bg-surface-1 p-4">
          <form
            className="flex flex-wrap items-end gap-3"
            onSubmit={(e) => {
              e.preventDefault();
              if (name.trim()) create.mutate();
            }}
          >
            <label className="min-w-56 flex-1 space-y-1 text-sm">
              <span className="text-text-secondary">Name</span>
              <input
                // biome-ignore lint/a11y/noAutofocus: the user just asked to create one
                autoFocus
                value={name}
                onChange={(e) => setName(e.target.value)}
                className="h-9 w-full rounded-md border border-border bg-canvas px-3 text-text-primary outline-none focus:border-accent"
                required
              />
            </label>
            <Button type="submit" variant="primary" size="sm" disabled={create.isPending}>
              Create
            </Button>
            <Button
              type="button"
              size="sm"
              onClick={() => {
                setName("");
                create.reset();
                setOpen(false);
              }}
            >
              Cancel
            </Button>
            {create.isError && (
              <p className="w-full text-sm text-danger" role="alert">
                We couldn't create the customer. Try again.
              </p>
            )}
          </form>
        </div>
      )}

      <QueryFeedback query={query} noun="customers" />
      {query.data && query.data.items.length === 0 && (
        <EmptyState
          icon={Building2Icon}
          title="No customers yet"
          description="Create a customer to attach sites, assets and work orders."
          action={
            canCreate ? (
              <Button variant="primary" size="sm" onClick={() => setOpen(true)}>
                New customer
              </Button>
            ) : undefined
          }
        />
      )}
      {query.data && query.data.items.length > 0 && (
        <div className="overflow-x-auto rounded-lg border border-border">
          <table className="w-full min-w-[32rem] text-left text-sm">
            <thead className="border-b border-border bg-surface-2 text-text-secondary">
              <tr>
                <th className="px-4 py-2.5 font-medium">Name</th>
                <th className="px-4 py-2.5 font-medium">Status</th>
              </tr>
            </thead>
            <tbody>
              {query.data.items.map((c) => (
                <tr key={c.id} className="border-b border-border last:border-0">
                  <td className="px-4 py-2.5 font-medium text-text-primary">{c.name}</td>
                  <td className="px-4 py-2.5 capitalize text-text-secondary">{c.status}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
