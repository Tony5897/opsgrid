// Package seed loads deterministic demo tenants for local development (G1).
// It runs as opsgrid_app and uses InTenantTx — never BYPASSRLS.
package seed

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Tony5897/opsgrid/internal/platform/database"
)

// DemoIssuer matches OIDC_ISSUER_URL / Keycloak frontend hostname.
const DemoIssuer = "http://localhost:8180/realms/opsgrid"

// Fixed demo identities (pinned Keycloak user ids = OIDC sub).
var (
	OrgCascade   = uuid.MustParse("01939a00-0001-7000-8000-000000000001")
	OrgNorthstar = uuid.MustParse("01939a00-0002-7000-8000-000000000002")

	UserOwen  = uuid.MustParse("01939a10-0001-7000-8000-000000000001")
	UserDana  = uuid.MustParse("01939a10-0002-7000-8000-000000000002")
	UserMaria = uuid.MustParse("01939a10-0003-7000-8000-000000000003")
	UserJames = uuid.MustParse("01939a10-0004-7000-8000-000000000004")
	UserNina  = uuid.MustParse("01939a10-0005-7000-8000-000000000005")
	UserAlex  = uuid.MustParse("01939a10-0006-7000-8000-000000000006")

	// Keycloak subjects (= realm user "id" fields).
	SubOwen  = "01939b00-0001-7000-8000-000000000001"
	SubDana  = "01939b00-0002-7000-8000-000000000002"
	SubMaria = "01939b00-0003-7000-8000-000000000003"
	SubJames = "01939b00-0004-7000-8000-000000000004"
	SubNina  = "01939b00-0005-7000-8000-000000000005"
	SubAlex  = "01939b00-0006-7000-8000-000000000006"
)

type userSpec struct {
	id          uuid.UUID
	subject     string
	email       string
	displayName string
}

type locSpec struct {
	id       uuid.UUID
	name, tz string
}

type membershipSpec struct {
	org, user uuid.UUID
	role      string
}

// Run upserts Cascade / Northstar orgs, locations, demo users and memberships.
func Run(ctx context.Context, db *database.DB, log *slog.Logger) error {
	users := []userSpec{
		{UserOwen, SubOwen, "owen@cascade.example", "Owen Park"},
		{UserDana, SubDana, "dana@cascade.example", "Dana Reyes"},
		{UserMaria, SubMaria, "maria@cascade.example", "Maria Chen"},
		{UserJames, SubJames, "james@cascade.example", "James Okafor"},
		{UserNina, SubNina, "nina@northstar.example", "Nina Larsen"},
		{UserAlex, SubAlex, "alex@opsgrid.example", "Alex Morgan"},
	}
	for _, u := range users {
		if err := upsertUser(ctx, db, u); err != nil {
			return fmt.Errorf("user %s: %w", u.email, err)
		}
	}

	if err := upsertOrg(ctx, db, OrgCascade, "Cascade Facilities", "cascade-facilities", []locSpec{
		{uuid.MustParse("01939a20-0001-7000-8000-000000000001"), "Portland", "America/Los_Angeles"},
		{uuid.MustParse("01939a20-0002-7000-8000-000000000002"), "Salem", "America/Los_Angeles"},
		{uuid.MustParse("01939a20-0003-7000-8000-000000000003"), "Eugene", "America/Los_Angeles"},
	}); err != nil {
		return err
	}
	if err := upsertOrg(ctx, db, OrgNorthstar, "Northstar Mechanical", "northstar-mechanical", []locSpec{
		{uuid.MustParse("01939a20-0011-7000-8000-000000000011"), "Seattle", "America/Los_Angeles"},
		{uuid.MustParse("01939a20-0012-7000-8000-000000000012"), "Tacoma", "America/Los_Angeles"},
	}); err != nil {
		return err
	}

	memberships := []membershipSpec{
		{OrgCascade, UserOwen, "owner"},
		{OrgCascade, UserDana, "dispatcher"},
		{OrgCascade, UserMaria, "technician"},
		{OrgCascade, UserJames, "technician"},
		{OrgCascade, UserAlex, "dispatcher"},
		{OrgNorthstar, UserNina, "dispatcher"},
		{OrgNorthstar, UserAlex, "viewer"},
	}
	for _, m := range memberships {
		if err := upsertMembership(ctx, db, m); err != nil {
			return fmt.Errorf("membership %s/%s: %w", m.org, m.user, err)
		}
	}

	if err := seedG2Domain(ctx, db); err != nil {
		return err
	}

	log.Info("demo seed complete",
		slog.String("cascade", OrgCascade.String()),
		slog.String("northstar", OrgNorthstar.String()),
		slog.Int("users", len(users)),
		slog.Int("memberships", len(memberships)))
	return nil
}

// Fixed G2 demo identities (01939a30–01939a35 range).
var (
	CustCascadeHarbor   = uuid.MustParse("01939a30-0001-7000-8000-000000000001")
	CustCascadeMetro    = uuid.MustParse("01939a30-0002-7000-8000-000000000002")
	CustCascadeRiver    = uuid.MustParse("01939a30-0003-7000-8000-000000000003")
	CustNorthstarAlpine = uuid.MustParse("01939a30-0011-7000-8000-000000000011")
	CustNorthstarBay    = uuid.MustParse("01939a30-0012-7000-8000-000000000012")

	ContactHarborPrimary = uuid.MustParse("01939a31-0001-7000-8000-000000000001")
	ContactMetroPrimary  = uuid.MustParse("01939a31-0002-7000-8000-000000000002")
	ContactRiverPrimary  = uuid.MustParse("01939a31-0003-7000-8000-000000000003")
	ContactAlpinePrimary = uuid.MustParse("01939a31-0011-7000-8000-000000000011")

	SiteHarborHQ   = uuid.MustParse("01939a32-0001-7000-8000-000000000001")
	SiteMetroPlant = uuid.MustParse("01939a32-0002-7000-8000-000000000002")
	SiteRiverYard  = uuid.MustParse("01939a32-0003-7000-8000-000000000003")
	SiteAlpineShop = uuid.MustParse("01939a32-0011-7000-8000-000000000011")
	SiteBayDepot   = uuid.MustParse("01939a32-0012-7000-8000-000000000012")

	AssetHarborChiller = uuid.MustParse("01939a33-0001-7000-8000-000000000001")
	AssetMetroAHU      = uuid.MustParse("01939a33-0002-7000-8000-000000000002")
	AssetRiverBoiler   = uuid.MustParse("01939a33-0003-7000-8000-000000000003")
	AssetAlpineRTU     = uuid.MustParse("01939a33-0011-7000-8000-000000000011")
	AssetBayCompressor = uuid.MustParse("01939a33-0012-7000-8000-000000000012")

	TechMaria = uuid.MustParse("01939a34-0003-7000-8000-000000000003")
	TechJames = uuid.MustParse("01939a34-0004-7000-8000-000000000004")

	WOCascadeDraft1     = uuid.MustParse("01939a35-0001-7000-8000-000000000001")
	WOCascadeScheduled1 = uuid.MustParse("01939a35-0002-7000-8000-000000000002")
	WOCascadeDraft2     = uuid.MustParse("01939a35-0003-7000-8000-000000000003")

	LocCascadePortland = uuid.MustParse("01939a20-0001-7000-8000-000000000001")
)

func seedG2Domain(ctx context.Context, db *database.DB) error {
	for _, org := range []uuid.UUID{OrgCascade, OrgNorthstar} {
		if err := upsertCounter(ctx, db, org); err != nil {
			return fmt.Errorf("counter %s: %w", org, err)
		}
	}

	cascadeCustomers := []struct {
		id, contact uuid.UUID
		name, cname string
	}{
		{CustCascadeHarbor, ContactHarborPrimary, "Harbor Retail Group", "Pat Okonkwo"},
		{CustCascadeMetro, ContactMetroPrimary, "Metro Clinics", "Sam Nguyen"},
		{CustCascadeRiver, ContactRiverPrimary, "Riverfront Properties", "Lee Ortega"},
	}
	for _, c := range cascadeCustomers {
		if err := upsertCustomer(ctx, db, OrgCascade, c.id, c.name); err != nil {
			return err
		}
		if err := upsertContact(ctx, db, OrgCascade, c.id, c.contact, c.cname); err != nil {
			return err
		}
	}
	if err := upsertCustomer(ctx, db, OrgNorthstar, CustNorthstarAlpine, "Alpine Lodges"); err != nil {
		return err
	}
	if err := upsertContact(ctx, db, OrgNorthstar, CustNorthstarAlpine, ContactAlpinePrimary, "Chris Hale"); err != nil {
		return err
	}
	if err := upsertCustomer(ctx, db, OrgNorthstar, CustNorthstarBay, "Bay Mechanical Co"); err != nil {
		return err
	}

	sites := []struct {
		org, cust, site uuid.UUID
		name, tz        string
	}{
		{OrgCascade, CustCascadeHarbor, SiteHarborHQ, "Harbor HQ", "America/Los_Angeles"},
		{OrgCascade, CustCascadeMetro, SiteMetroPlant, "Metro Plant", "America/Los_Angeles"},
		{OrgCascade, CustCascadeRiver, SiteRiverYard, "River Yard", "America/Los_Angeles"},
		{OrgNorthstar, CustNorthstarAlpine, SiteAlpineShop, "Alpine Shop", "America/Los_Angeles"},
		{OrgNorthstar, CustNorthstarBay, SiteBayDepot, "Bay Depot", "America/Los_Angeles"},
	}
	for _, s := range sites {
		if err := upsertSite(ctx, db, s.org, s.cust, s.site, s.name, s.tz); err != nil {
			return err
		}
	}

	assets := []struct {
		org, site, asset uuid.UUID
		name             string
	}{
		{OrgCascade, SiteHarborHQ, AssetHarborChiller, "Chiller-1"},
		{OrgCascade, SiteMetroPlant, AssetMetroAHU, "AHU-West"},
		{OrgCascade, SiteRiverYard, AssetRiverBoiler, "Boiler-A"},
		{OrgNorthstar, SiteAlpineShop, AssetAlpineRTU, "RTU-3"},
		{OrgNorthstar, SiteBayDepot, AssetBayCompressor, "Compressor-2"},
	}
	for _, a := range assets {
		if err := upsertAsset(ctx, db, a.org, a.site, a.asset, a.name); err != nil {
			return err
		}
	}

	if err := upsertTechProfile(ctx, db, OrgCascade, TechMaria, UserMaria, LocCascadePortland, []string{"hvac", "electrical"}); err != nil {
		return err
	}
	if err := upsertTechProfile(ctx, db, OrgCascade, TechJames, UserJames, LocCascadePortland, []string{"plumbing", "hvac"}); err != nil {
		return err
	}

	wos := []struct {
		id                         uuid.UUID
		number                     int64
		title, status, priority    string
		customer, site, asset, loc uuid.UUID
	}{
		{WOCascadeDraft1, 1, "Quarterly chiller inspection", "draft", "normal", CustCascadeHarbor, SiteHarborHQ, AssetHarborChiller, LocCascadePortland},
		{WOCascadeScheduled1, 2, "AHU filter replacement", "scheduled", "high", CustCascadeMetro, SiteMetroPlant, AssetMetroAHU, LocCascadePortland},
		{WOCascadeDraft2, 3, "Boiler safeties check", "draft", "normal", CustCascadeRiver, SiteRiverYard, AssetRiverBoiler, LocCascadePortland},
	}
	for _, wo := range wos {
		if err := upsertWorkOrder(ctx, db, OrgCascade, wo.id, wo.number, wo.title, wo.status, wo.priority, wo.customer, wo.site, wo.asset, wo.loc); err != nil {
			return err
		}
	}
	// Keep counter ahead of seeded numbers.
	return db.InTenantTx(ctx, database.Scope{OrganizationID: OrgCascade}, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE app.organization_counters SET value = GREATEST(value, 3)
			WHERE organization_id = $1 AND name = 'work_order'`, OrgCascade)
		return err
	})
}

func upsertCounter(ctx context.Context, db *database.DB, org uuid.UUID) error {
	return db.InTenantTx(ctx, database.Scope{OrganizationID: org}, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO app.organization_counters (organization_id, name, value)
			VALUES ($1, 'work_order', 0)
			ON CONFLICT (organization_id, name) DO NOTHING`, org)
		return err
	})
}

func upsertCustomer(ctx context.Context, db *database.DB, org, id uuid.UUID, name string) error {
	return db.InTenantTx(ctx, database.Scope{OrganizationID: org}, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO app.customers (id, organization_id, name, status)
			VALUES ($1, $2, $3, 'active')
			ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, updated_at = now()`,
			id, org, name)
		return err
	})
}

func upsertContact(ctx context.Context, db *database.DB, org, customerID, id uuid.UUID, name string) error {
	return db.InTenantTx(ctx, database.Scope{OrganizationID: org}, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO app.customer_contacts (id, organization_id, customer_id, name, is_primary)
			VALUES ($1, $2, $3, $4, true)
			ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, updated_at = now()`,
			id, org, customerID, name)
		return err
	})
}

func upsertSite(ctx context.Context, db *database.DB, org, customerID, id uuid.UUID, name, tz string) error {
	return db.InTenantTx(ctx, database.Scope{OrganizationID: org}, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO app.sites (id, organization_id, customer_id, name, timezone)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, timezone = EXCLUDED.timezone, updated_at = now()`,
			id, org, customerID, name, tz)
		return err
	})
}

func upsertAsset(ctx context.Context, db *database.DB, org, siteID, id uuid.UUID, name string) error {
	return db.InTenantTx(ctx, database.Scope{OrganizationID: org}, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO app.assets (id, organization_id, site_id, name, status)
			VALUES ($1, $2, $3, $4, 'active')
			ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, updated_at = now()`,
			id, org, siteID, name)
		return err
	})
}

func upsertTechProfile(ctx context.Context, db *database.DB, org, id, userID, homeLoc uuid.UUID, skills []string) error {
	return db.InTenantTx(ctx, database.Scope{OrganizationID: org, UserID: userID}, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO app.technician_profiles (id, organization_id, user_id, skills, home_location_id)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (id) DO UPDATE
			SET skills = EXCLUDED.skills, home_location_id = EXCLUDED.home_location_id, updated_at = now()`,
			id, org, userID, skills, homeLoc)
		return err
	})
}

func upsertWorkOrder(
	ctx context.Context, db *database.DB,
	org, id uuid.UUID, number int64, title, status, priority string,
	customerID, siteID, assetID, locationID uuid.UUID,
) error {
	return db.InTenantTx(ctx, database.Scope{OrganizationID: org}, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO app.work_orders (
				id, organization_id, number, title, status, priority,
				customer_id, site_id, asset_id, location_id
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			ON CONFLICT (id) DO UPDATE
			SET title = EXCLUDED.title, status = EXCLUDED.status, priority = EXCLUDED.priority, updated_at = now()`,
			id, org, number, title, status, priority, customerID, siteID, assetID, locationID)
		return err
	})
}

func upsertUser(ctx context.Context, db *database.DB, u userSpec) error {
	return db.InSystemTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO app.users (id, issuer, subject, email, display_name)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (issuer, subject) DO UPDATE
			SET email = EXCLUDED.email,
			    display_name = EXCLUDED.display_name,
			    updated_at = now()`,
			u.id, DemoIssuer, u.subject, u.email, u.displayName)
		return err
	})
}

func upsertOrg(ctx context.Context, db *database.DB, orgID uuid.UUID, name, slug string, locs []locSpec) error {
	scope := database.Scope{OrganizationID: orgID}
	if err := db.InTenantTx(ctx, scope, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO app.organizations (id, name, slug)
			VALUES ($1, $2, $3)
			ON CONFLICT (id) DO UPDATE
			SET name = EXCLUDED.name, slug = EXCLUDED.slug, updated_at = now()`,
			orgID, name, slug)
		return err
	}); err != nil {
		return fmt.Errorf("org %s: %w", slug, err)
	}
	for _, loc := range locs {
		if err := db.InTenantTx(ctx, scope, func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO app.locations (id, organization_id, name, timezone)
				VALUES ($1, $2, $3, $4)
				ON CONFLICT (id) DO UPDATE
				SET name = EXCLUDED.name, timezone = EXCLUDED.timezone, updated_at = now()`,
				loc.id, orgID, loc.name, loc.tz)
			return err
		}); err != nil {
			return fmt.Errorf("location %s: %w", loc.name, err)
		}
	}
	return nil
}

func upsertMembership(ctx context.Context, db *database.DB, m membershipSpec) error {
	return db.InTenantTx(ctx, database.Scope{OrganizationID: m.org, UserID: m.user}, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO app.organization_memberships (organization_id, user_id, role, status)
			VALUES ($1, $2, $3, 'active')
			ON CONFLICT (organization_id, user_id) DO UPDATE
			SET role = EXCLUDED.role, status = 'active', updated_at = now()`,
			m.org, m.user, m.role)
		return err
	})
}
