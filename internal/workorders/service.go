package workorders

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

const sortSpecCreatedID = "created_at_desc,id"

// WorkOrder is the aggregate root.
type WorkOrder struct {
	ID              uuid.UUID
	OrganizationID  uuid.UUID
	Number          int64
	Title           string
	Description     *string
	Status          Status
	Priority        string
	CustomerID      uuid.UUID
	SiteID          uuid.UUID
	AssetID         *uuid.UUID
	LocationID      *uuid.UUID
	Version         int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
	AllowedCommands []Command
}

// Note is a work-order note.
type Note struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	WorkOrderID    uuid.UUID
	AuthorUserID   uuid.UUID
	Body           string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Page is a keyset page of work orders.
type Page struct {
	Items      []WorkOrder
	NextCursor *string
}

// CreateInput creates a draft work order.
type CreateInput struct {
	Title       string
	Description *string
	Priority    string
	CustomerID  uuid.UUID
	SiteID      uuid.UUID
	AssetID     *uuid.UUID
	LocationID  *uuid.UUID
}

// Service loads and mutates work orders under RLS.
type Service struct {
	db           *database.DB
	clock        clock.Clock
	cursorSecret []byte
	authz        *authz.Authorizer
}

// New returns a workorders Service.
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

// List returns work orders with optional status and full-text filters.
func (s *Service) List(ctx context.Context, orgID uuid.UUID, limit int, cursor *string, status *Status, q *string) (Page, error) {
	if _, err := s.require(ctx, authz.PermissionWorkOrderRead); err != nil {
		return Page{}, err
	}
	limit = pagination.ClampLimit(&limit)
	cur, err := pagination.ParseCursor(s.cursorSecret, cursor)
	if err != nil {
		return Page{}, apperr.New(apperr.CodeValidationFailed, "Invalid cursor.")
	}
	var afterCreated time.Time
	var afterID uuid.UUID
	if cur.ID != "" {
		if cur.SortSpec != "" && cur.SortSpec != sortSpecCreatedID {
			return Page{}, apperr.New(apperr.CodeValidationFailed, "Invalid cursor.")
		}
		afterID, err = uuid.Parse(cur.ID)
		if err != nil {
			return Page{}, apperr.New(apperr.CodeValidationFailed, "Invalid cursor.")
		}
		if len(cur.SortKeyValues) > 0 {
			switch v := cur.SortKeyValues[0].(type) {
			case string:
				afterCreated, _ = time.Parse(time.RFC3339Nano, v)
			}
		}
	}
	statusFilter := ""
	if status != nil {
		statusFilter = string(*status)
	}
	qFilter := ""
	if q != nil {
		qFilter = strings.TrimSpace(*q)
	}

	var items []WorkOrder
	err = s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID}, func(ctx context.Context, tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			SELECT id, organization_id, number, title, description, status, priority,
			       customer_id, site_id, asset_id, location_id, version, created_at, updated_at
			FROM app.work_orders
			WHERE ($1 = '' OR status = $1)
			  AND ($2 = '' OR search @@ plainto_tsquery('english', $2))
			  AND ($3::timestamptz IS NULL OR (created_at, id) < ($3::timestamptz, $4::uuid))
			ORDER BY created_at DESC, id DESC
			LIMIT $5`,
			statusFilter, qFilter, nullTime(afterCreated), afterID, limit+1)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var wo WorkOrder
			if err := scanWO(rows, &wo); err != nil {
				return err
			}
			wo.AllowedCommands = AllowedCommands(wo.Status)
			items = append(items, wo)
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
			SortKeyValues: []any{last.CreatedAt.UTC().Format(time.RFC3339Nano)},
			ID:            last.ID.String(),
			SortSpec:      sortSpecCreatedID,
		})
		if encErr != nil {
			return Page{}, encErr
		}
		next = &tok
	}
	return Page{Items: items, NextCursor: next}, nil
}

func nullTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t
}

// Get returns one work order.
func (s *Service) Get(ctx context.Context, orgID, workOrderID uuid.UUID) (WorkOrder, error) {
	if _, err := s.require(ctx, authz.PermissionWorkOrderRead); err != nil {
		return WorkOrder{}, err
	}
	var wo WorkOrder
	err := s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID}, func(ctx context.Context, tx pgx.Tx) error {
		return scanWORow(ctx, tx, workOrderID, &wo)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return WorkOrder{}, apperr.NotFound("Work order")
	}
	if err != nil {
		return WorkOrder{}, err
	}
	wo.AllowedCommands = AllowedCommands(wo.Status)
	return wo, nil
}

// Create allocates a number and inserts a draft work order.
func (s *Service) Create(ctx context.Context, orgID uuid.UUID, in CreateInput, idemKey, requestID string, body []byte) (WorkOrder, bool, error) {
	actor, err := s.require(ctx, authz.PermissionWorkOrderCreate)
	if err != nil {
		return WorkOrder{}, false, err
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return WorkOrder{}, false, apperr.Validation(apperr.FieldError{Field: "title", Message: "required"})
	}
	priority := in.Priority
	if priority == "" {
		priority = "normal"
	}
	switch priority {
	case "low", "normal", "high", "urgent":
	default:
		return WorkOrder{}, false, apperr.Validation(apperr.FieldError{Field: "priority", Message: "invalid"})
	}
	fp := idempotency.Fingerprint("POST", "/v1/organizations/{orgId}/work-orders", body)
	var out WorkOrder
	var replayed bool
	err = s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID, UserID: actor.UserID}, func(ctx context.Context, tx pgx.Tx) error {
		claim, cerr := idempotency.Claim(ctx, tx, orgID, actor.UserID, "work_orders.create", idemKey, fp, s.clock.Now())
		if cerr != nil {
			return cerr
		}
		if claim.Replay != nil {
			replayed = true
			if err := json.Unmarshal(claim.Replay.Body, &out); err != nil {
				return err
			}
			out.AllowedCommands = AllowedCommands(out.Status)
			return nil
		}
		if err := ensureFK(ctx, tx, "customers", in.CustomerID, "Customer"); err != nil {
			return err
		}
		if err := ensureFK(ctx, tx, "sites", in.SiteID, "Site"); err != nil {
			return err
		}
		if in.AssetID != nil {
			if err := ensureFK(ctx, tx, "assets", *in.AssetID, "Asset"); err != nil {
				return err
			}
		}
		if in.LocationID != nil {
			if err := ensureFK(ctx, tx, "locations", *in.LocationID, "Location"); err != nil {
				return err
			}
		}
		var number int64
		if err := tx.QueryRow(ctx, `
			UPDATE app.organization_counters
			SET value = value + 1
			WHERE organization_id = $1 AND name = 'work_order'
			RETURNING value`, orgID).Scan(&number); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return apperr.New(apperr.CodeInternal, "Work-order counter is not initialized for this organization.")
			}
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO app.work_orders (
				organization_id, number, title, description, status, priority,
				customer_id, site_id, asset_id, location_id
			) VALUES ($1,$2,$3,$4,'draft',$5,$6,$7,$8,$9)
			RETURNING id, organization_id, number, title, description, status, priority,
			          customer_id, site_id, asset_id, location_id, version, created_at, updated_at`,
			orgID, number, title, in.Description, priority,
			in.CustomerID, in.SiteID, in.AssetID, in.LocationID,
		).Scan(
			&out.ID, &out.OrganizationID, &out.Number, &out.Title, &out.Description, &out.Status, &out.Priority,
			&out.CustomerID, &out.SiteID, &out.AssetID, &out.LocationID, &out.Version, &out.CreatedAt, &out.UpdatedAt,
		); err != nil {
			return err
		}
		out.AllowedCommands = AllowedCommands(out.Status)
		if err := audit.Record(ctx, tx, audit.Event{
			OrganizationID: orgID, ActorUserID: actor.UserID,
			EntityType: "work_order", EntityID: out.ID, Action: "create",
			RequestID: requestID, After: out,
		}); err != nil {
			return err
		}
		return idempotency.Complete(ctx, tx, orgID, actor.UserID, "work_orders.create", idemKey, 201, out)
	})
	return out, replayed, err
}

// Transition applies a domain command (schedule/unschedule/...).
func (s *Service) Transition(ctx context.Context, orgID, workOrderID uuid.UUID, cmd Command, idemKey, requestID string) (WorkOrder, error) {
	actor, err := s.require(ctx, authz.PermissionWorkOrderUpdate)
	if err != nil {
		return WorkOrder{}, err
	}
	fp := idempotency.Fingerprint("POST", fmt.Sprintf("/v1/organizations/{orgId}/work-orders/{workOrderId}/%s", cmd), nil)
	op := fmt.Sprintf("work_orders.%s:%s", cmd, workOrderID)
	var out WorkOrder
	err = s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID, UserID: actor.UserID}, func(ctx context.Context, tx pgx.Tx) error {
		claim, cerr := idempotency.Claim(ctx, tx, orgID, actor.UserID, op, idemKey, fp, s.clock.Now())
		if cerr != nil {
			return cerr
		}
		if claim.Replay != nil {
			if err := json.Unmarshal(claim.Replay.Body, &out); err != nil {
				return err
			}
			out.AllowedCommands = AllowedCommands(out.Status)
			return nil
		}
		var before WorkOrder
		if err := scanWORow(ctx, tx, workOrderID, &before); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return apperr.NotFound("Work order")
			}
			return err
		}
		next, terr := Transition(before.Status, cmd)
		if terr != nil {
			return terr
		}
		err := tx.QueryRow(ctx, `
			UPDATE app.work_orders SET status = $2, version = version + 1
			WHERE id = $1 AND version = $3
			RETURNING id, organization_id, number, title, description, status, priority,
			          customer_id, site_id, asset_id, location_id, version, created_at, updated_at`,
			workOrderID, string(next), before.Version,
		).Scan(
			&out.ID, &out.OrganizationID, &out.Number, &out.Title, &out.Description, &out.Status, &out.Priority,
			&out.CustomerID, &out.SiteID, &out.AssetID, &out.LocationID, &out.Version, &out.CreatedAt, &out.UpdatedAt,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.VersionConflict(before.Version)
		}
		if err != nil {
			return err
		}
		out.AllowedCommands = AllowedCommands(out.Status)
		if err := audit.Record(ctx, tx, audit.Event{
			OrganizationID: orgID, ActorUserID: actor.UserID,
			EntityType: "work_order", EntityID: out.ID, Action: string(cmd),
			RequestID: requestID, Before: before, After: out,
		}); err != nil {
			return err
		}
		return idempotency.Complete(ctx, tx, orgID, actor.UserID, op, idemKey, 200, out)
	})
	return out, err
}

// ListNotes returns notes for a work order.
func (s *Service) ListNotes(ctx context.Context, orgID, workOrderID uuid.UUID) ([]Note, error) {
	if _, err := s.require(ctx, authz.PermissionWorkOrderRead); err != nil {
		return nil, err
	}
	var out []Note
	err := s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID}, func(ctx context.Context, tx pgx.Tx) error {
		if err := ensureFK(ctx, tx, "work_orders", workOrderID, "Work order"); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, organization_id, work_order_id, author_user_id, body, created_at, updated_at
			FROM app.work_order_notes
			WHERE work_order_id = $1
			ORDER BY created_at ASC, id ASC`, workOrderID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var n Note
			if err := rows.Scan(&n.ID, &n.OrganizationID, &n.WorkOrderID, &n.AuthorUserID, &n.Body, &n.CreatedAt, &n.UpdatedAt); err != nil {
				return err
			}
			out = append(out, n)
		}
		return rows.Err()
	})
	return out, err
}

// CreateNote appends a note.
func (s *Service) CreateNote(ctx context.Context, orgID, workOrderID uuid.UUID, bodyText, idemKey, requestID string, rawBody []byte) (Note, bool, error) {
	actor, err := s.require(ctx, authz.PermissionWorkOrderUpdate)
	if err != nil {
		return Note{}, false, err
	}
	bodyText = strings.TrimSpace(bodyText)
	if bodyText == "" {
		return Note{}, false, apperr.Validation(apperr.FieldError{Field: "body", Message: "required"})
	}
	fp := idempotency.Fingerprint("POST", "/v1/organizations/{orgId}/work-orders/{workOrderId}/notes", rawBody)
	op := fmt.Sprintf("work_orders.notes.create:%s", workOrderID)
	var out Note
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
		if err := ensureFK(ctx, tx, "work_orders", workOrderID, "Work order"); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO app.work_order_notes (organization_id, work_order_id, author_user_id, body)
			VALUES ($1, $2, $3, $4)
			RETURNING id, organization_id, work_order_id, author_user_id, body, created_at, updated_at`,
			orgID, workOrderID, actor.UserID, bodyText,
		).Scan(&out.ID, &out.OrganizationID, &out.WorkOrderID, &out.AuthorUserID, &out.Body, &out.CreatedAt, &out.UpdatedAt); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Event{
			OrganizationID: orgID, ActorUserID: actor.UserID,
			EntityType: "work_order_note", EntityID: out.ID, Action: "create",
			RequestID: requestID, After: out,
		}); err != nil {
			return err
		}
		return idempotency.Complete(ctx, tx, orgID, actor.UserID, op, idemKey, 201, out)
	})
	return out, replayed, err
}

type scannable interface {
	Scan(dest ...any) error
}

func scanWO(row scannable, wo *WorkOrder) error {
	var status string
	err := row.Scan(
		&wo.ID, &wo.OrganizationID, &wo.Number, &wo.Title, &wo.Description, &status, &wo.Priority,
		&wo.CustomerID, &wo.SiteID, &wo.AssetID, &wo.LocationID, &wo.Version, &wo.CreatedAt, &wo.UpdatedAt,
	)
	wo.Status = Status(status)
	return err
}

func scanWORow(ctx context.Context, tx pgx.Tx, id uuid.UUID, wo *WorkOrder) error {
	row := tx.QueryRow(ctx, `
		SELECT id, organization_id, number, title, description, status, priority,
		       customer_id, site_id, asset_id, location_id, version, created_at, updated_at
		FROM app.work_orders WHERE id = $1`, id)
	return scanWO(row, wo)
}

func ensureFK(ctx context.Context, tx pgx.Tx, table string, id uuid.UUID, label string) error {
	var q string
	switch table {
	case "customers":
		q = `SELECT 1 FROM app.customers WHERE id = $1`
	case "sites":
		q = `SELECT 1 FROM app.sites WHERE id = $1`
	case "assets":
		q = `SELECT 1 FROM app.assets WHERE id = $1`
	case "locations":
		q = `SELECT 1 FROM app.locations WHERE id = $1`
	case "work_orders":
		q = `SELECT 1 FROM app.work_orders WHERE id = $1`
	default:
		return fmt.Errorf("workorders: unknown fk table %q", table)
	}
	var n int
	err := tx.QueryRow(ctx, q, id).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return apperr.NotFound(label)
	}
	return err
}
