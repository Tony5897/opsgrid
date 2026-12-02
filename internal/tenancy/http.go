package tenancy

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/platform/authn"
	"github.com/Tony5897/opsgrid/internal/platform/authz"
	"github.com/Tony5897/opsgrid/internal/platform/httpx"
)

// MembershipChecker is the slice of *Service that ResolveOrg needs.
type MembershipChecker interface {
	ActiveMembership(ctx context.Context, userID, orgID uuid.UUID) (Membership, error)
}

// ResolveOrg re-reads active membership for path {orgId} on every request.
// Missing/removed membership → 404 TENANT_NOT_FOUND.
//
// It must run after route matching (api.Handler installs it as a
// generated-handler middleware) because it reads the {orgId} path value the
// router bound. Routes without {orgId} pass through untouched.
func ResolveOrg(svc MembershipChecker, log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := r.PathValue("orgId")
			if raw == "" {
				next.ServeHTTP(w, r)
				return
			}
			orgID, err := uuid.Parse(raw)
			if err != nil {
				httpx.WriteError(w, r, log, apperr.New(apperr.CodeValidationFailed, "Invalid organization id."))
				return
			}
			p, ok := authn.PrincipalFromContext(r.Context())
			if !ok {
				httpx.WriteError(w, r, log, apperr.New(apperr.CodeAuthenticationRequired, "Sign in to continue."))
				return
			}
			m, err := svc.ActiveMembership(r.Context(), p.UserID, orgID)
			if err != nil {
				httpx.WriteError(w, r, log, err)
				return
			}
			ctx := context.WithValue(r.Context(), authzPrincipalKey{}, authz.Principal{
				UserID:         m.UserID,
				OrganizationID: m.OrganizationID,
				Role:           m.Role,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type authzPrincipalKey struct{}

// AuthzPrincipalFromContext returns the authz principal set by ResolveOrg.
func AuthzPrincipalFromContext(ctx context.Context) (authz.Principal, bool) {
	p, ok := ctx.Value(authzPrincipalKey{}).(authz.Principal)
	return p, ok
}

// PrincipalForOrg returns the principal ResolveOrg attached and fails closed
// unless it was resolved for orgID — the organization the caller is about to
// scope its tenant transaction to. A mismatch answers 404 TENANT_NOT_FOUND so
// it never reveals whether another organization exists.
func PrincipalForOrg(ctx context.Context, orgID uuid.UUID) (authz.Principal, error) {
	p, ok := AuthzPrincipalFromContext(ctx)
	if !ok {
		return authz.Principal{}, apperr.New(apperr.CodeAuthenticationRequired, "Sign in to continue.")
	}
	if p.OrganizationID != orgID {
		return authz.Principal{}, apperr.New(apperr.CodeTenantNotFound, "Organization not found.")
	}
	return p, nil
}
