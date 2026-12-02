package api_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/Tony5897/opsgrid/internal/api"
	"github.com/Tony5897/opsgrid/internal/api/gen"
	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/platform/authn"
	"github.com/Tony5897/opsgrid/internal/platform/authz"
	"github.com/Tony5897/opsgrid/internal/tenancy"
)

var (
	memberOrg = uuid.MustParse("01939a00-0001-7000-8000-000000000001")
	otherOrg  = uuid.MustParse("01939a00-0002-7000-8000-000000000002")
	userID    = uuid.MustParse("01939a00-0000-7000-8000-0000000000aa")
)

// oneOrgMembership is a member of memberOrg only.
type oneOrgMembership struct{ calls int }

func (m *oneOrgMembership) ActiveMembership(_ context.Context, uid, orgID uuid.UUID) (tenancy.Membership, error) {
	m.calls++
	if uid != userID || orgID != memberOrg {
		return tenancy.Membership{}, apperr.New(apperr.CodeTenantNotFound, "Organization not found.")
	}
	return tenancy.Membership{OrganizationID: orgID, UserID: uid, Role: authz.RoleDispatcher}, nil
}

// probeServer answers ListCustomers with the principal the domain layer
// would see, so the test exercises the real route + middleware wiring.
type probeServer struct {
	api.Server
	seen *authz.Principal
}

func (s *probeServer) ListCustomers(ctx context.Context, req gen.ListCustomersRequestObject) (gen.ListCustomersResponseObject, error) {
	p, err := tenancy.PrincipalForOrg(ctx, req.OrgId)
	if err != nil {
		return nil, err
	}
	*s.seen = p
	return gen.ListCustomers200JSONResponse{Items: []gen.Customer{}}, nil
}

func tenantHandler(t *testing.T) (http.Handler, *oneOrgMembership, *authz.Principal) {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	members := &oneOrgMembership{}
	seen := &authz.Principal{}
	h := api.Handler(&probeServer{seen: seen}, http.NewServeMux(), log, tenancy.ResolveOrg(members, log))
	// Stand in for the session middleware that runs in front of the API.
	signedIn := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r.WithContext(authn.ContextWithPrincipal(r.Context(), authn.Principal{UserID: userID})))
	})
	return signedIn, members, seen
}

func problemCode(t *testing.T, rr *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode problem: %v (body %s)", err, rr.Body.String())
	}
	return body.Code
}

// Regression: ResolveOrg used to wrap the API mux from outside, where
// {orgId} is not yet bound, so every tenant route answered 401.
func TestTenantRouteResolvesMembershipAfterRouting(t *testing.T) {
	t.Parallel()
	h, members, seen := tenantHandler(t)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/v1/organizations/"+memberOrg.String()+"/customers", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", rr.Code, rr.Body.String())
	}
	if members.calls != 1 {
		t.Fatalf("membership checked %d times, want 1", members.calls)
	}
	if seen.OrganizationID != memberOrg || seen.UserID != userID || seen.Role != authz.RoleDispatcher {
		t.Fatalf("principal %+v", *seen)
	}
}

func TestTenantRouteRejectsNonMemberOrg(t *testing.T) {
	t.Parallel()
	h, _, _ := tenantHandler(t)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/v1/organizations/"+otherOrg.String()+"/customers", nil))
	if rr.Code != http.StatusNotFound || problemCode(t, rr) != string(apperr.CodeTenantNotFound) {
		t.Fatalf("status %d, body %s", rr.Code, rr.Body.String())
	}
}

func TestNonTenantRouteSkipsMembership(t *testing.T) {
	t.Parallel()
	h, members, _ := tenantHandler(t)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/v1/meta", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d", rr.Code)
	}
	if members.calls != 0 {
		t.Fatalf("membership checked %d times on /v1/meta", members.calls)
	}
}
