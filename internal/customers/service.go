// Package customers owns customer and contact aggregates (Gate 2).
package customers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

// Customer is a tenant customer row.
type Customer struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	Name           string
	Status         string
	Version        int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Contact is a customer contact row.
type Contact struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	CustomerID     uuid.UUID
	Name           string
	Email          *string
	Phone          *string
	Title          *string
	IsPrimary      bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Page is a keyset page of customers.
type Page struct {
	Items      []Customer
	NextCursor *string
}

// CreateInput is the create-customer command.
type CreateInput struct {
	Name   string
	Status string
}

// UpdateInput is the update-customer command.
type UpdateInput struct {
	Name    *string
	Status  *string
	Version int64
}

// ContactCreateInput creates a contact.
type ContactCreateInput struct {
	Name      string
	Email     *string
	Phone     *string
	Title     *string
	IsPrimary bool
}

// ContactUpdateInput patches a contact.
type ContactUpdateInput struct {
	Name      *string
	Email     *string
	Phone     *string
	Title     *string
	IsPrimary *bool
}

// Service loads and mutates customers under RLS.
type Service struct {
	db           *database.DB
	clock        clock.Clock
	cursorSecret []byte
	authz        *authz.Authorizer
}

// New returns a customers Service.
func New(db *database.DB, clk clock.Clock, cursorSecret []byte) *Service {
	if clk == nil {
		clk = clock.Real{}
	}
	return &Service{db: db, clock: clk, cursorSecret: cursorSecret, authz: authz.New()}
}

func (s *Service) require(ctx context.Context, orgID uuid.UUID, perm authz.Permission) (authz.Principal, error) {
	p, err := tenancy.PrincipalForOrg(ctx, orgID)
	if err != nil {
		return authz.Principal{}, err
	}
	if !s.authz.Can(ctx, p, perm, nil) {
		return authz.Principal{}, apperr.Forbidden()
	}
	return p, nil
}

// List returns a keyset page ordered by name, id.
func (s *Service) List(ctx context.Context, orgID uuid.UUID, limit int, cursor *string) (Page, error) {
	if _, err := s.require(ctx, orgID, authz.PermissionCustomerRead); err != nil {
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

	var items []Customer
	err = s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID}, func(ctx context.Context, tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			SELECT id, organization_id, name, status, version, created_at, updated_at
			FROM app.customers
			WHERE ($1 = '' OR (name, id) > ($1::text, $2::uuid))
			ORDER BY name ASC, id ASC
			LIMIT $3`, afterName, afterID, limit+1)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var c Customer
			if err := rows.Scan(&c.ID, &c.OrganizationID, &c.Name, &c.Status, &c.Version, &c.CreatedAt, &c.UpdatedAt); err != nil {
				return err
			}
			items = append(items, c)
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

// Get returns one customer.
func (s *Service) Get(ctx context.Context, orgID, customerID uuid.UUID) (Customer, error) {
	if _, err := s.require(ctx, orgID, authz.PermissionCustomerRead); err != nil {
		return Customer{}, err
	}
	return s.get(ctx, orgID, customerID)
}

func (s *Service) get(ctx context.Context, orgID, customerID uuid.UUID) (Customer, error) {
	var c Customer
	err := s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID}, func(ctx context.Context, tx pgx.Tx) error {
		return scanCustomer(ctx, tx, customerID, &c)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Customer{}, apperr.NotFound("Customer")
	}
	return c, err
}

// Create inserts a customer with idempotency.
func (s *Service) Create(ctx context.Context, orgID uuid.UUID, in CreateInput, idemKey, requestID string, body []byte) (Customer, bool, error) {
	actor, err := s.require(ctx, orgID, authz.PermissionCustomerCreate)
	if err != nil {
		return Customer{}, false, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return Customer{}, false, apperr.Validation(apperr.FieldError{Field: "name", Message: "required"})
	}
	status := in.Status
	if status == "" {
		status = "active"
	}
	if status != "active" && status != "inactive" {
		return Customer{}, false, apperr.Validation(apperr.FieldError{Field: "status", Message: "must be active or inactive"})
	}

	fp := idempotency.Fingerprint("POST", "/v1/organizations/{orgId}/customers", body)
	var out Customer
	var replayed bool
	err = s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID, UserID: actor.UserID}, func(ctx context.Context, tx pgx.Tx) error {
		claim, cerr := idempotency.Claim(ctx, tx, orgID, actor.UserID, "customers.create", idemKey, fp, s.clock.Now())
		if cerr != nil {
			return cerr
		}
		if claim.Replay != nil {
			replayed = true
			return json.Unmarshal(claim.Replay.Body, &out)
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO app.customers (organization_id, name, status)
			VALUES ($1, $2, $3)
			RETURNING id, organization_id, name, status, version, created_at, updated_at`,
			orgID, name, status,
		).Scan(&out.ID, &out.OrganizationID, &out.Name, &out.Status, &out.Version, &out.CreatedAt, &out.UpdatedAt); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Event{
			OrganizationID: orgID,
			ActorUserID:    actor.UserID,
			EntityType:     "customer",
			EntityID:       out.ID,
			Action:         "create",
			RequestID:      requestID,
			After:          out,
		}); err != nil {
			return err
		}
		return idempotency.Complete(ctx, tx, orgID, actor.UserID, "customers.create", idemKey, 201, out)
	})
	return out, replayed, err
}

// Update patches a customer with version concurrency.
func (s *Service) Update(ctx context.Context, orgID, customerID uuid.UUID, in UpdateInput, requestID string) (Customer, error) {
	actor, err := s.require(ctx, orgID, authz.PermissionCustomerUpdate)
	if err != nil {
		return Customer{}, err
	}
	if in.Version < 1 {
		return Customer{}, apperr.Validation(apperr.FieldError{Field: "version", Message: "required"})
	}
	var out Customer
	err = s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID, UserID: actor.UserID}, func(ctx context.Context, tx pgx.Tx) error {
		var before Customer
		if err := scanCustomer(ctx, tx, customerID, &before); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return apperr.NotFound("Customer")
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
			if status != "active" && status != "inactive" {
				return apperr.Validation(apperr.FieldError{Field: "status", Message: "must be active or inactive"})
			}
		}
		err := tx.QueryRow(ctx, `
			UPDATE app.customers
			SET name = $2, status = $3, version = version + 1
			WHERE id = $1 AND version = $4
			RETURNING id, organization_id, name, status, version, created_at, updated_at`,
			customerID, name, status, in.Version,
		).Scan(&out.ID, &out.OrganizationID, &out.Name, &out.Status, &out.Version, &out.CreatedAt, &out.UpdatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.VersionConflict(before.Version)
		}
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			OrganizationID: orgID,
			ActorUserID:    actor.UserID,
			EntityType:     "customer",
			EntityID:       out.ID,
			Action:         "update",
			RequestID:      requestID,
			Before:         before,
			After:          out,
		})
	})
	return out, err
}

// Delete soft-deletes a customer (status → inactive).
func (s *Service) Delete(ctx context.Context, orgID, customerID uuid.UUID, requestID string) error {
	actor, err := s.require(ctx, orgID, authz.PermissionCustomerDelete)
	if err != nil {
		return err
	}
	return s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID, UserID: actor.UserID}, func(ctx context.Context, tx pgx.Tx) error {
		var before Customer
		if err := scanCustomer(ctx, tx, customerID, &before); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return apperr.NotFound("Customer")
			}
			return err
		}
		var after Customer
		err := tx.QueryRow(ctx, `
			UPDATE app.customers
			SET status = 'inactive', version = version + 1
			WHERE id = $1
			RETURNING id, organization_id, name, status, version, created_at, updated_at`,
			customerID,
		).Scan(&after.ID, &after.OrganizationID, &after.Name, &after.Status, &after.Version, &after.CreatedAt, &after.UpdatedAt)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			OrganizationID: orgID,
			ActorUserID:    actor.UserID,
			EntityType:     "customer",
			EntityID:       after.ID,
			Action:         "delete",
			RequestID:      requestID,
			Before:         before,
			After:          after,
		})
	})
}

// ListContacts returns contacts for a customer.
func (s *Service) ListContacts(ctx context.Context, orgID, customerID uuid.UUID) ([]Contact, error) {
	if _, err := s.require(ctx, orgID, authz.PermissionCustomerRead); err != nil {
		return nil, err
	}
	var out []Contact
	err := s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID}, func(ctx context.Context, tx pgx.Tx) error {
		if err := ensureCustomer(ctx, tx, customerID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, organization_id, customer_id, name, email::text, phone, title, is_primary, created_at, updated_at
			FROM app.customer_contacts
			WHERE customer_id = $1
			ORDER BY is_primary DESC, name ASC, id ASC`, customerID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var c Contact
			if err := rows.Scan(&c.ID, &c.OrganizationID, &c.CustomerID, &c.Name, &c.Email, &c.Phone, &c.Title, &c.IsPrimary, &c.CreatedAt, &c.UpdatedAt); err != nil {
				return err
			}
			out = append(out, c)
		}
		return rows.Err()
	})
	return out, err
}

// CreateContact inserts a contact with idempotency.
func (s *Service) CreateContact(ctx context.Context, orgID, customerID uuid.UUID, in ContactCreateInput, idemKey, requestID string, body []byte) (Contact, bool, error) {
	actor, err := s.require(ctx, orgID, authz.PermissionCustomerUpdate)
	if err != nil {
		return Contact{}, false, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return Contact{}, false, apperr.Validation(apperr.FieldError{Field: "name", Message: "required"})
	}
	fp := idempotency.Fingerprint("POST", "/v1/organizations/{orgId}/customers/{customerId}/contacts", body)
	op := fmt.Sprintf("customers.contacts.create:%s", customerID)
	var out Contact
	var replayed bool
	err = s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID, UserID: actor.UserID}, func(ctx context.Context, tx pgx.Tx) error {
		claim, cerr := idempotency.Claim(ctx, tx, orgID, actor.UserID, op, idemKey, fp, s.clock.Now())
		if cerr != nil {
			return cerr
		}
		if claim.Replay != nil {
			replayed = true
			return json.Unmarshal(claim.Replay.Body, &out)
		}
		if err := ensureCustomer(ctx, tx, customerID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO app.customer_contacts (organization_id, customer_id, name, email, phone, title, is_primary)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, organization_id, customer_id, name, email::text, phone, title, is_primary, created_at, updated_at`,
			orgID, customerID, name, in.Email, in.Phone, in.Title, in.IsPrimary,
		).Scan(&out.ID, &out.OrganizationID, &out.CustomerID, &out.Name, &out.Email, &out.Phone, &out.Title, &out.IsPrimary, &out.CreatedAt, &out.UpdatedAt); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Event{
			OrganizationID: orgID,
			ActorUserID:    actor.UserID,
			EntityType:     "customer_contact",
			EntityID:       out.ID,
			Action:         "create",
			RequestID:      requestID,
			After:          out,
		}); err != nil {
			return err
		}
		return idempotency.Complete(ctx, tx, orgID, actor.UserID, op, idemKey, 201, out)
	})
	return out, replayed, err
}

// UpdateContact patches a contact.
func (s *Service) UpdateContact(ctx context.Context, orgID, customerID, contactID uuid.UUID, in ContactUpdateInput, requestID string) (Contact, error) {
	actor, err := s.require(ctx, orgID, authz.PermissionCustomerUpdate)
	if err != nil {
		return Contact{}, err
	}
	var out Contact
	err = s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID, UserID: actor.UserID}, func(ctx context.Context, tx pgx.Tx) error {
		var before Contact
		if err := scanContact(ctx, tx, customerID, contactID, &before); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return apperr.NotFound("Contact")
			}
			return err
		}
		name, email, phone, title, primary := before.Name, before.Email, before.Phone, before.Title, before.IsPrimary
		if in.Name != nil {
			name = strings.TrimSpace(*in.Name)
			if name == "" {
				return apperr.Validation(apperr.FieldError{Field: "name", Message: "required"})
			}
		}
		if in.Email != nil {
			email = in.Email
		}
		if in.Phone != nil {
			phone = in.Phone
		}
		if in.Title != nil {
			title = in.Title
		}
		if in.IsPrimary != nil {
			primary = *in.IsPrimary
		}
		err := tx.QueryRow(ctx, `
			UPDATE app.customer_contacts
			SET name = $3, email = $4, phone = $5, title = $6, is_primary = $7
			WHERE id = $1 AND customer_id = $2
			RETURNING id, organization_id, customer_id, name, email::text, phone, title, is_primary, created_at, updated_at`,
			contactID, customerID, name, email, phone, title, primary,
		).Scan(&out.ID, &out.OrganizationID, &out.CustomerID, &out.Name, &out.Email, &out.Phone, &out.Title, &out.IsPrimary, &out.CreatedAt, &out.UpdatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("Contact")
		}
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Event{
			OrganizationID: orgID,
			ActorUserID:    actor.UserID,
			EntityType:     "customer_contact",
			EntityID:       out.ID,
			Action:         "update",
			RequestID:      requestID,
			Before:         before,
			After:          out,
		})
	})
	return out, err
}

// DeleteContact removes a contact.
func (s *Service) DeleteContact(ctx context.Context, orgID, customerID, contactID uuid.UUID, requestID string) error {
	actor, err := s.require(ctx, orgID, authz.PermissionCustomerUpdate)
	if err != nil {
		return err
	}
	return s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID, UserID: actor.UserID}, func(ctx context.Context, tx pgx.Tx) error {
		var before Contact
		if err := scanContact(ctx, tx, customerID, contactID, &before); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return apperr.NotFound("Contact")
			}
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM app.customer_contacts WHERE id = $1 AND customer_id = $2`, contactID, customerID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return apperr.NotFound("Contact")
		}
		return audit.Record(ctx, tx, audit.Event{
			OrganizationID: orgID,
			ActorUserID:    actor.UserID,
			EntityType:     "customer_contact",
			EntityID:       contactID,
			Action:         "delete",
			RequestID:      requestID,
			Before:         before,
		})
	})
}

func scanCustomer(ctx context.Context, tx pgx.Tx, id uuid.UUID, c *Customer) error {
	return tx.QueryRow(ctx, `
		SELECT id, organization_id, name, status, version, created_at, updated_at
		FROM app.customers WHERE id = $1`, id).
		Scan(&c.ID, &c.OrganizationID, &c.Name, &c.Status, &c.Version, &c.CreatedAt, &c.UpdatedAt)
}

func scanContact(ctx context.Context, tx pgx.Tx, customerID, contactID uuid.UUID, c *Contact) error {
	return tx.QueryRow(ctx, `
		SELECT id, organization_id, customer_id, name, email::text, phone, title, is_primary, created_at, updated_at
		FROM app.customer_contacts WHERE id = $1 AND customer_id = $2`, contactID, customerID).
		Scan(&c.ID, &c.OrganizationID, &c.CustomerID, &c.Name, &c.Email, &c.Phone, &c.Title, &c.IsPrimary, &c.CreatedAt, &c.UpdatedAt)
}

func ensureCustomer(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	var n int
	err := tx.QueryRow(ctx, `SELECT 1 FROM app.customers WHERE id = $1`, id).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return apperr.NotFound("Customer")
	}
	return err
}
