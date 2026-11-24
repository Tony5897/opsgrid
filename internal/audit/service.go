package audit

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/platform/authz"
	"github.com/Tony5897/opsgrid/internal/platform/database"
	"github.com/Tony5897/opsgrid/internal/platform/pagination"
	"github.com/Tony5897/opsgrid/internal/tenancy"
)

const sortSpecCreatedID = "created_at_desc,id"

// ListedEvent is an audit row for API listing.
type ListedEvent struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	ActorUserID    *uuid.UUID
	EntityType     string
	EntityID       uuid.UUID
	Action         string
	RequestID      *string
	Before         map[string]any
	After          map[string]any
	CreatedAt      time.Time
}

// Page is a keyset page of audit events.
type Page struct {
	Items      []ListedEvent
	NextCursor *string
}

// Service lists audit events under RLS.
type Service struct {
	db           *database.DB
	cursorSecret []byte
	authz        *authz.Authorizer
}

// NewService returns an audit list Service.
func NewService(db *database.DB, cursorSecret []byte) *Service {
	return &Service{db: db, cursorSecret: cursorSecret, authz: authz.New()}
}

// List returns recent audit events newest-first.
func (s *Service) List(ctx context.Context, orgID uuid.UUID, limit int, cursor *string) (Page, error) {
	p, ok := tenancy.AuthzPrincipalFromContext(ctx)
	if !ok {
		return Page{}, apperr.New(apperr.CodeAuthenticationRequired, "Sign in to continue.")
	}
	if !s.authz.Can(ctx, p, authz.PermissionAuditRead, nil) {
		return Page{}, apperr.Forbidden()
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
			if v, ok := cur.SortKeyValues[0].(string); ok {
				afterCreated, _ = time.Parse(time.RFC3339Nano, v)
			}
		}
	}
	var afterCreatedArg any
	if !afterCreated.IsZero() {
		afterCreatedArg = afterCreated
	}

	var items []ListedEvent
	err = s.db.InTenantTx(ctx, database.Scope{OrganizationID: orgID}, func(ctx context.Context, tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			SELECT id, organization_id, actor_user_id, entity_type, entity_id, action,
			       request_id, before, after, created_at
			FROM app.audit_events
			WHERE ($1::timestamptz IS NULL OR (created_at, id) < ($1::timestamptz, $2::uuid))
			ORDER BY created_at DESC, id DESC
			LIMIT $3`, afterCreatedArg, afterID, limit+1)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var e ListedEvent
			var beforeRaw, afterRaw []byte
			if err := rows.Scan(
				&e.ID, &e.OrganizationID, &e.ActorUserID, &e.EntityType, &e.EntityID, &e.Action,
				&e.RequestID, &beforeRaw, &afterRaw, &e.CreatedAt,
			); err != nil {
				return err
			}
			if len(beforeRaw) > 0 {
				_ = json.Unmarshal(beforeRaw, &e.Before)
			}
			if len(afterRaw) > 0 {
				_ = json.Unmarshal(afterRaw, &e.After)
			}
			items = append(items, e)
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
