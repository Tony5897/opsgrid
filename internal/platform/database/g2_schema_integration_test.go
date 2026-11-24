//go:build integration

package database_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Tony5897/opsgrid/internal/platform/database"
	"github.com/Tony5897/opsgrid/internal/platform/database/dbtest"
)

// Cross-tenant composite FKs for customers → contacts and customers → sites.
func TestG2CrossOrgCompositeFKs(t *testing.T) {
	t.Parallel()
	tdb := dbtest.New(t)
	app := tdb.Open(t, "opsgrid_app", 2)
	ctx := context.Background()

	orgA, orgB := uuid.New(), uuid.New()
	custA, custB := uuid.New(), uuid.New()

	insertOrg := func(scope, id uuid.UUID, slug string) error {
		return app.InTenantTx(ctx, database.Scope{OrganizationID: scope}, func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx,
				`INSERT INTO app.organizations (id, name, slug) VALUES ($1, $2, $3)`,
				id, "Org "+slug, slug)
			return err
		})
	}
	insertCustomer := func(scope, org, cust uuid.UUID, name string) error {
		return app.InTenantTx(ctx, database.Scope{OrganizationID: scope}, func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx,
				`INSERT INTO app.customers (id, organization_id, name) VALUES ($1, $2, $3)`,
				cust, org, name)
			return err
		})
	}

	if err := insertOrg(orgA, orgA, "g2a-"+orgA.String()[:8]); err != nil {
		t.Fatalf("insert org A: %v", err)
	}
	if err := insertOrg(orgB, orgB, "g2b-"+orgB.String()[:8]); err != nil {
		t.Fatalf("insert org B: %v", err)
	}
	if err := insertCustomer(orgA, orgA, custA, "Customer A"); err != nil {
		t.Fatalf("insert customer A: %v", err)
	}
	if err := insertCustomer(orgB, orgB, custB, "Customer B"); err != nil {
		t.Fatalf("insert customer B: %v", err)
	}

	// Contact under org A scoped to org B's customer → FK or RLS rejection.
	err := app.InTenantTx(ctx, database.Scope{OrganizationID: orgA}, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO app.customer_contacts (organization_id, customer_id, name)
			VALUES ($1, $2, 'Spoof Contact')`,
			orgA, custB)
		return err
	})
	assertCrossOrgRejected(t, err, "cross-org contact FK")

	// Site under org A scoped to org B's customer → FK or RLS rejection.
	err = app.InTenantTx(ctx, database.Scope{OrganizationID: orgA}, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO app.sites (organization_id, customer_id, name, timezone)
			VALUES ($1, $2, 'Spoof Site', 'America/Los_Angeles')`,
			orgA, custB)
		return err
	})
	assertCrossOrgRejected(t, err, "cross-org site FK")

	// Same-tenant contact + site succeed.
	err = app.InTenantTx(ctx, database.Scope{OrganizationID: orgA}, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.customer_contacts (organization_id, customer_id, name)
			VALUES ($1, $2, 'Primary')`,
			orgA, custA); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO app.sites (organization_id, customer_id, name, timezone)
			VALUES ($1, $2, 'HQ', 'America/Los_Angeles')`,
			orgA, custA)
		return err
	})
	if err != nil {
		t.Fatalf("same-tenant inserts: %v", err)
	}
}

func assertCrossOrgRejected(t *testing.T, err error, label string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected rejection, got nil", label)
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("%s: err = %v, want PgError", label, err)
	}
	switch pgErr.Code {
	case database.SQLStateForeignKeyViolation, database.SQLStateInsufficientPriv:
		return
	default:
		t.Fatalf("%s: SQLSTATE %s, want 23503 or 42501; err = %v", label, pgErr.Code, err)
	}
}
