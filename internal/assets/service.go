// Package assets owns site asset aggregates (Gate 2).
package assets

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

// Asset is a site asset row.
type Asset struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	SiteID         uuid.UUID
	Name           string
	Status         string
	Version        int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Page is a keyset page of assets.
type Page struct {
	Items      []Asset
	NextCursor *string
}

// CreateInput creates an asset.
type CreateInput struct {
	SiteID uuid.UUID
	Name   string
	Status string
}

// UpdateInput patches an asset.
type UpdateInput struct {
	Name    *string
	Status  *string
	Version int64
}

// Service loads and mutates assets under RLS.
type Service struct {
	db           *database.DB
	clock        clock.Clock
	cursorSecret []byte
	authz        *authz.Authorizer
}

// New returns an assets Service.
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

// List returns assets ordered by name, id.
func (s *Service) List(ctx context.Context, orgID uuid.UUID, limit int, cursor *string) (Page, error) {
	if _, err := s.require(ctx, authz.PermissionAssetRead); err != nil {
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
	var items []Asset
	err = s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID}, func(ctx context.Context, tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			SELECT id, organization_id, site_id, name, status, version, created_at, updated_at
			FROM app.assets
			WHERE ($1 = '' OR (name, id) > ($1::text, $2::uuid))
			ORDER BY name ASC, id ASC
			LIMIT $3`, afterName, afterID, limit+1)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var a Asset
			if err := rows.Scan(&a.ID, &a.OrganizationID, &a.SiteID, &a.Name, &a.Status, &a.Version, &a.CreatedAt, &a.UpdatedAt); err != nil {
				return err
			}
			items = append(items, a)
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

// Get returns one asset.
func (s *Service) Get(ctx context.Context, orgID, assetID uuid.UUID) (Asset, error) {
	if _, err := s.require(ctx, authz.PermissionAssetRead); err != nil {
		return Asset{}, err
	}
	var a Asset
	err := s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID}, func(ctx context.Context, tx pgx.Tx) error {
		return scanAsset(ctx, tx, assetID, &a)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Asset{}, apperr.NotFound("Asset")
	}
	return a, err
}

// Create inserts an asset.
func (s *Service) Create(ctx context.Context, orgID uuid.UUID, in CreateInput, idemKey, requestID string, body []byte) (Asset, bool, error) {
	actor, err := s.require(ctx, authz.PermissionAssetCreate)
	if err != nil {
		return Asset{}, false, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return Asset{}, false, apperr.Validation(apperr.FieldError{Field: "name", Message: "required"})
	}
	status := in.Status
	if status == "" {
		status = "active"
	}
	if status != "active" && status != "inactive" && status != "retired" {
		return Asset{}, false, apperr.Validation(apperr.FieldError{Field: "status", Message: "invalid"})
	}
	fp := idempotency.Fingerprint("POST", "/v1/organizations/{orgId}/assets", body)
	var out Asset
	var replayed bool
	err = s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID, UserID: actor.UserID}, func(ctx context.Context, tx pgx.Tx) error {
		claim, cerr := idempotency.Claim(ctx, tx, orgID, actor.UserID, "assets.create", idemKey, fp, s.clock.Now())
		if cerr != nil {
			return cerr
		}
		if claim.Replay != nil {
			replayed = true
			return json.Unmarshal(claim.Replay.Body, &out)
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT 1 FROM app.sites WHERE id = $1`, in.SiteID).Scan(&n); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return apperr.NotFound("Site")
			}
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO app.assets (organization_id, site_id, name, status)
			VALUES ($1, $2, $3, $4)
			RETURNING id, organization_id, site_id, name, status, version, created_at, updated_at`,
			orgID, in.SiteID, name, status,
		).Scan(&out.ID, &out.OrganizationID, &out.SiteID, &out.Name, &out.Status, &out.Version, &out.CreatedAt, &out.UpdatedAt); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Event{
			OrganizationID: orgID, ActorUserID: actor.UserID,
			EntityType: "asset", EntityID: out.ID, Action: "create",
			RequestID: requestID, After: out,
		}); err != nil {
			return err
		}
		return idempotency.Complete(ctx, tx, orgID, actor.UserID, "assets.create", idemKey, 201, out)
	})
	return out, replayed, err
}

// Update patches an asset.
func (s *Service) Update(ctx context.Context, orgID, assetID uuid.UUID, in UpdateInput, requestID string) (Asset, error) {
	actor, err := s.require(ctx, authz.PermissionAssetUpdate)
	if err != nil {
		return Asset{}, err
	}
	if in.Version < 1 {
		return Asset{}, apperr.Validation(apperr.FieldError{Field: "version", Message: "required"})
	}
	var out Asset
	err = s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID, UserID: actor.UserID}, func(ctx context.Context, tx pgx.Tx) error {
		var before Asset
		if err := scanAsset(ctx, tx, assetID, &before); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return apperr.NotFound("Asset")
			}
			return err
		}
		if before.Version != in.Version {
			return apperr.VersionConflict(before.Version)
		}
		name, status := before.Name, before.Status
		if in.Name != nil {
			name = strings.TrimSpace(*in.Name)
			if name == "" {
				return apperr.Validation(apperr.FieldError{Field: "name", Message: "required"})
			}
		}
		if in.Status != nil {
			status = *in.Status
			if status != "active" && status != "inactive" && status != "retired" {
				return apperr.Validation(apperr.FieldError{Field: "status", Message: "invalid"})
			}
		}
		err := tx.QueryRow(ctx, `
			UPDATE app.assets SET name = $2, status = $3, version = version + 1
			WHERE id = $1 AND version = $4
			RETURNING id, organization_id, site_id, name, status, version, created_at, updated_at`,
			assetID, name, status, in.Version,
		).Scan(&out.ID, &out.OrganizationID, &out.SiteID, &out.Name, &out.Status, &out.Version, &out.CreatedAt, &out.UpdatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.VersionConflict(before.Version)
		}
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			OrganizationID: orgID, ActorUserID: actor.UserID,
			EntityType: "asset", EntityID: out.ID, Action: "update",
			RequestID: requestID, Before: before, After: out,
		})
	})
	return out, err
}

// Delete removes an asset.
func (s *Service) Delete(ctx context.Context, orgID, assetID uuid.UUID, requestID string) error {
	actor, err := s.require(ctx, authz.PermissionAssetDelete)
	if err != nil {
		return err
	}
	return s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID, UserID: actor.UserID}, func(ctx context.Context, tx pgx.Tx) error {
		var before Asset
		if err := scanAsset(ctx, tx, assetID, &before); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return apperr.NotFound("Asset")
			}
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM app.assets WHERE id = $1`, assetID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return apperr.NotFound("Asset")
		}
		return audit.Record(ctx, tx, audit.Event{
			OrganizationID: orgID, ActorUserID: actor.UserID,
			EntityType: "asset", EntityID: assetID, Action: "delete",
			RequestID: requestID, Before: before,
		})
	})
}

func scanAsset(ctx context.Context, tx pgx.Tx, id uuid.UUID, a *Asset) error {
	return tx.QueryRow(ctx, `
		SELECT id, organization_id, site_id, name, status, version, created_at, updated_at
		FROM app.assets WHERE id = $1`, id).
		Scan(&a.ID, &a.OrganizationID, &a.SiteID, &a.Name, &a.Status, &a.Version, &a.CreatedAt, &a.UpdatedAt)
}
