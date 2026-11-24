// Package sites owns customer site aggregates (Gate 2). Authz uses customer.*.
package sites

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Tony5897/opsgrid/internal/audit"
	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/platform/authz"
	"github.com/Tony5897/opsgrid/internal/platform/clock"
	"github.com/Tony5897/opsgrid/internal/platform/database"
	"github.com/Tony5897/opsgrid/internal/platform/idempotency"
	"github.com/Tony5897/opsgrid/internal/platform/pagination"
	"github.com/Tony5897/opsgrid/internal/tenancy"
)

const sortSpecNameID = "name,id"

// Site is a customer site row.
type Site struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	CustomerID     uuid.UUID
	Name           string
	Timezone       string
	AddressLine1   *string
	AddressLine2   *string
	City           *string
	Region         *string
	PostalCode     *string
	Country        *string
	Version        int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Page is a keyset page of sites.
type Page struct {
	Items      []Site
	NextCursor *string
}

// CreateInput creates a site.
type CreateInput struct {
	CustomerID   uuid.UUID
	Name         string
	Timezone     string
	AddressLine1 *string
	AddressLine2 *string
	City         *string
	Region       *string
	PostalCode   *string
	Country      *string
}

// UpdateInput patches a site.
type UpdateInput struct {
	Name         *string
	Timezone     *string
	AddressLine1 *string
	AddressLine2 *string
	City         *string
	Region       *string
	PostalCode   *string
	Country      *string
	Version      int64
}

// Service loads and mutates sites under RLS.
type Service struct {
	db           *database.DB
	clock        clock.Clock
	cursorSecret []byte
	authz        *authz.Authorizer
}

// New returns a sites Service.
func New(db *database.DB, clk clock.Clock, cursorSecret []byte) *Service {
	if clk == nil {
		clk = clock.Real{}
	}
	return &Service{db: db, clock: clk, cursorSecret: cursorSecret, authz: authz.New()}
}

func (s *Service) require(ctx context.Context, perm authz.Permission) (authz.Principal, error) {
	p, ok := tenancy.AuthzPrincipalFromContext(ctx)
	if !ok {
		return authz.Principal{}, apperr.New(apperr.CodeAuthenticationRequired, "Sign in to continue.")
	}
	if !s.authz.Can(ctx, p, perm, nil) {
		return authz.Principal{}, apperr.Forbidden()
	}
	return p, nil
}

// List returns sites ordered by name, id.
func (s *Service) List(ctx context.Context, orgID uuid.UUID, limit int, cursor *string) (Page, error) {
	if _, err := s.require(ctx, authz.PermissionCustomerRead); err != nil {
		return Page{}, err
	}
	limit = pagination.ClampLimit(&limit)
	cur, err := pagination.ParseCursor(s.cursorSecret, cursor)
	if err != nil {
		return Page{}, apperr.New(apperr.CodeValidationFailed, "Invalid cursor.")
	}
	var afterName string
	var afterID uuid.UUID
	if cur.ID != "" {
		if cur.SortSpec != "" && cur.SortSpec != sortSpecNameID {
			return Page{}, apperr.New(apperr.CodeValidationFailed, "Invalid cursor.")
		}
		afterID, err = uuid.Parse(cur.ID)
		if err != nil {
			return Page{}, apperr.New(apperr.CodeValidationFailed, "Invalid cursor.")
		}
		if len(cur.SortKeyValues) > 0 {
			if n, ok := cur.SortKeyValues[0].(string); ok {
				afterName = n
			}
		}
	}
	var items []Site
	err = s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID}, func(ctx context.Context, tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			SELECT id, organization_id, customer_id, name, timezone,
			       address_line1, address_line2, city, region, postal_code, country,
			       version, created_at, updated_at
			FROM app.sites
			WHERE ($1 = '' OR (name, id) > ($1::text, $2::uuid))
			ORDER BY name ASC, id ASC
			LIMIT $3`, afterName, afterID, limit+1)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var row Site
			if err := rows.Scan(
				&row.ID, &row.OrganizationID, &row.CustomerID, &row.Name, &row.Timezone,
				&row.AddressLine1, &row.AddressLine2, &row.City, &row.Region, &row.PostalCode, &row.Country,
				&row.Version, &row.CreatedAt, &row.UpdatedAt,
			); err != nil {
				return err
			}
			items = append(items, row)
		}
		return rows.Err()
	})
	if err != nil {
		return Page{}, err
	}
	var next *string
	if len(items) > limit {
		items = items[:limit]
		last := items[len(items)-1]
		tok, encErr := pagination.Encode(s.cursorSecret, pagination.Payload{
			SortKeyValues: []any{last.Name},
			ID:            last.ID.String(),
			SortSpec:      sortSpecNameID,
		})
		if encErr != nil {
			return Page{}, encErr
		}
		next = &tok
	}
	return Page{Items: items, NextCursor: next}, nil
}

// Get returns one site.
func (s *Service) Get(ctx context.Context, orgID, siteID uuid.UUID) (Site, error) {
	if _, err := s.require(ctx, authz.PermissionCustomerRead); err != nil {
		return Site{}, err
	}
	var row Site
	err := s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID}, func(ctx context.Context, tx pgx.Tx) error {
		return scanSite(ctx, tx, siteID, &row)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Site{}, apperr.NotFound("Site")
	}
	return row, err
}

// Create inserts a site.
func (s *Service) Create(ctx context.Context, orgID uuid.UUID, in CreateInput, idemKey, requestID string, body []byte) (Site, bool, error) {
	actor, err := s.require(ctx, authz.PermissionCustomerCreate)
	if err != nil {
		return Site{}, false, err
	}
	name := strings.TrimSpace(in.Name)
	tz := strings.TrimSpace(in.Timezone)
	if name == "" {
		return Site{}, false, apperr.Validation(apperr.FieldError{Field: "name", Message: "required"})
	}
	if tz == "" {
		return Site{}, false, apperr.Validation(apperr.FieldError{Field: "timezone", Message: "required"})
	}
	fp := idempotency.Fingerprint("POST", "/v1/organizations/{orgId}/sites", body)
	var out Site
	var replayed bool
	err = s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID, UserID: actor.UserID}, func(ctx context.Context, tx pgx.Tx) error {
		claim, cerr := idempotency.Claim(ctx, tx, orgID, actor.UserID, "sites.create", idemKey, fp, s.clock.Now())
		if cerr != nil {
			return cerr
		}
		if claim.Replay != nil {
			replayed = true
			return json.Unmarshal(claim.Replay.Body, &out)
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT 1 FROM app.customers WHERE id = $1`, in.CustomerID).Scan(&n); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return apperr.NotFound("Customer")
			}
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO app.sites (
				organization_id, customer_id, name, timezone,
				address_line1, address_line2, city, region, postal_code, country
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			RETURNING id, organization_id, customer_id, name, timezone,
			          address_line1, address_line2, city, region, postal_code, country,
			          version, created_at, updated_at`,
			orgID, in.CustomerID, name, tz,
			in.AddressLine1, in.AddressLine2, in.City, in.Region, in.PostalCode, in.Country,
		).Scan(
			&out.ID, &out.OrganizationID, &out.CustomerID, &out.Name, &out.Timezone,
			&out.AddressLine1, &out.AddressLine2, &out.City, &out.Region, &out.PostalCode, &out.Country,
			&out.Version, &out.CreatedAt, &out.UpdatedAt,
		); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Event{
			OrganizationID: orgID, ActorUserID: actor.UserID,
			EntityType: "site", EntityID: out.ID, Action: "create",
			RequestID: requestID, After: out,
		}); err != nil {
			return err
		}
		return idempotency.Complete(ctx, tx, orgID, actor.UserID, "sites.create", idemKey, 201, out)
	})
	return out, replayed, err
}

// Update patches a site.
func (s *Service) Update(ctx context.Context, orgID, siteID uuid.UUID, in UpdateInput, requestID string) (Site, error) {
	actor, err := s.require(ctx, authz.PermissionCustomerUpdate)
	if err != nil {
		return Site{}, err
	}
	if in.Version < 1 {
		return Site{}, apperr.Validation(apperr.FieldError{Field: "version", Message: "required"})
	}
	var out Site
	err = s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID, UserID: actor.UserID}, func(ctx context.Context, tx pgx.Tx) error {
		var before Site
		if err := scanSite(ctx, tx, siteID, &before); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return apperr.NotFound("Site")
			}
			return err
		}
		if before.Version != in.Version {
			return apperr.VersionConflict(before.Version)
		}
		name, tz := before.Name, before.Timezone
		a1, a2, city, region, postal, country := before.AddressLine1, before.AddressLine2, before.City, before.Region, before.PostalCode, before.Country
		if in.Name != nil {
			name = strings.TrimSpace(*in.Name)
			if name == "" {
				return apperr.Validation(apperr.FieldError{Field: "name", Message: "required"})
			}
		}
		if in.Timezone != nil {
			tz = strings.TrimSpace(*in.Timezone)
			if tz == "" {
				return apperr.Validation(apperr.FieldError{Field: "timezone", Message: "required"})
			}
		}
		if in.AddressLine1 != nil {
			a1 = in.AddressLine1
		}
		if in.AddressLine2 != nil {
			a2 = in.AddressLine2
		}
		if in.City != nil {
			city = in.City
		}
		if in.Region != nil {
			region = in.Region
		}
		if in.PostalCode != nil {
			postal = in.PostalCode
		}
		if in.Country != nil {
			country = in.Country
		}
		err := tx.QueryRow(ctx, `
			UPDATE app.sites SET
				name = $2, timezone = $3,
				address_line1 = $4, address_line2 = $5, city = $6, region = $7, postal_code = $8, country = $9,
				version = version + 1
			WHERE id = $1 AND version = $10
			RETURNING id, organization_id, customer_id, name, timezone,
			          address_line1, address_line2, city, region, postal_code, country,
			          version, created_at, updated_at`,
			siteID, name, tz, a1, a2, city, region, postal, country, in.Version,
		).Scan(
			&out.ID, &out.OrganizationID, &out.CustomerID, &out.Name, &out.Timezone,
			&out.AddressLine1, &out.AddressLine2, &out.City, &out.Region, &out.PostalCode, &out.Country,
			&out.Version, &out.CreatedAt, &out.UpdatedAt,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.VersionConflict(before.Version)
		}
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			OrganizationID: orgID, ActorUserID: actor.UserID,
			EntityType: "site", EntityID: out.ID, Action: "update",
			RequestID: requestID, Before: before, After: out,
		})
	})
	return out, err
}

// Delete removes a site.
func (s *Service) Delete(ctx context.Context, orgID, siteID uuid.UUID, requestID string) error {
	actor, err := s.require(ctx, authz.PermissionCustomerDelete)
	if err != nil {
		return err
	}
	return s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID, UserID: actor.UserID}, func(ctx context.Context, tx pgx.Tx) error {
		var before Site
		if err := scanSite(ctx, tx, siteID, &before); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return apperr.NotFound("Site")
			}
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM app.sites WHERE id = $1`, siteID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return apperr.NotFound("Site")
		}
		return audit.Record(ctx, tx, audit.Event{
			OrganizationID: orgID, ActorUserID: actor.UserID,
			EntityType: "site", EntityID: siteID, Action: "delete",
			RequestID: requestID, Before: before,
		})
	})
}

func scanSite(ctx context.Context, tx pgx.Tx, id uuid.UUID, row *Site) error {
	return tx.QueryRow(ctx, `
		SELECT id, organization_id, customer_id, name, timezone,
		       address_line1, address_line2, city, region, postal_code, country,
		       version, created_at, updated_at
		FROM app.sites WHERE id = $1`, id).Scan(
		&row.ID, &row.OrganizationID, &row.CustomerID, &row.Name, &row.Timezone,
		&row.AddressLine1, &row.AddressLine2, &row.City, &row.Region, &row.PostalCode, &row.Country,
		&row.Version, &row.CreatedAt, &row.UpdatedAt,
	)
}
