// Package api adapts the generated OpenAPI strict-server interface
// (internal/api/gen) to OpsGrid's HTTP platform: request decoding errors and
// handler errors become RFC 9457 problems through httpx.WriteError, and the
// generated routes mount on a standard ServeMux.
//
// Domain modules implement their slice of gen.StrictServerInterface in their
// own http.go adapters; Server composes them.
package api

import (
	"context"
	"log/slog"
	"net/http"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/Tony5897/opsgrid/internal/api/gen"
	"github.com/Tony5897/opsgrid/internal/assets"
	"github.com/Tony5897/opsgrid/internal/audit"
	"github.com/Tony5897/opsgrid/internal/customers"
	"github.com/Tony5897/opsgrid/internal/identity"
	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/platform/authn"
	"github.com/Tony5897/opsgrid/internal/platform/buildinfo"
	"github.com/Tony5897/opsgrid/internal/platform/httpx"
	"github.com/Tony5897/opsgrid/internal/sites"
	"github.com/Tony5897/opsgrid/internal/tenancy"
	"github.com/Tony5897/opsgrid/internal/workorders"
)

// Server implements gen.StrictServerInterface by composing domain handlers.
type Server struct {
	Identity   *identity.Service
	Tenancy    *tenancy.Service
	Customers  *customers.Handler
	Sites      *sites.Handler
	Assets     *assets.Handler
	WorkOrders *workorders.Handler
	Audit      *audit.Handler
}

var _ gen.StrictServerInterface = (*Server)(nil)

// GetMeta returns build information.
func (*Server) GetMeta(context.Context, gen.GetMetaRequestObject) (gen.GetMetaResponseObject, error) {
	return gen.GetMeta200JSONResponse{
		Service: gen.Opsgrid,
		Version: buildinfo.Version,
		Commit:  buildinfo.Short(),
	}, nil
}

// GetMe returns the authenticated caller and active memberships.
func (s *Server) GetMe(ctx context.Context, _ gen.GetMeRequestObject) (gen.GetMeResponseObject, error) {
	p, ok := authn.PrincipalFromContext(ctx)
	if !ok {
		return nil, apperr.New(apperr.CodeAuthenticationRequired, "Sign in to continue.")
	}
	me, err := s.Identity.GetMe(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	var email *openapi_types.Email
	if me.User.Email != nil && *me.User.Email != "" {
		e := openapi_types.Email(*me.User.Email)
		email = &e
	}
	out := gen.Me{
		User: gen.MeUser{
			Id:          me.User.ID,
			DisplayName: me.User.DisplayName,
			Email:       email,
		},
		Memberships: make([]gen.MeMembership, 0, len(me.Memberships)),
	}
	for _, m := range me.Memberships {
		out.Memberships = append(out.Memberships, gen.MeMembership{
			OrganizationId: m.OrganizationID,
			Slug:           m.Slug,
			Name:           m.Name,
			Role:           gen.MembershipRole(m.Role),
			Permissions:    m.Permissions,
		})
	}
	return gen.GetMe200JSONResponse(out), nil
}

// GetOrganization returns an org the caller may access.
func (s *Server) GetOrganization(ctx context.Context, req gen.GetOrganizationRequestObject) (gen.GetOrganizationResponseObject, error) {
	p, ok := authn.PrincipalFromContext(ctx)
	if !ok {
		return nil, apperr.New(apperr.CodeAuthenticationRequired, "Sign in to continue.")
	}
	org, err := s.Tenancy.GetOrganization(ctx, p.UserID, req.OrgId)
	if err != nil {
		return nil, err
	}
	return gen.GetOrganization200JSONResponse{
		Id:   org.ID,
		Slug: org.Slug,
		Name: org.Name,
	}, nil
}

func (s *Server) ListCustomers(ctx context.Context, req gen.ListCustomersRequestObject) (gen.ListCustomersResponseObject, error) {
	return s.Customers.ListCustomers(ctx, req)
}

func (s *Server) CreateCustomer(ctx context.Context, req gen.CreateCustomerRequestObject) (gen.CreateCustomerResponseObject, error) {
	return s.Customers.CreateCustomer(ctx, req)
}

func (s *Server) GetCustomer(ctx context.Context, req gen.GetCustomerRequestObject) (gen.GetCustomerResponseObject, error) {
	return s.Customers.GetCustomer(ctx, req)
}

func (s *Server) UpdateCustomer(ctx context.Context, req gen.UpdateCustomerRequestObject) (gen.UpdateCustomerResponseObject, error) {
	return s.Customers.UpdateCustomer(ctx, req)
}

func (s *Server) DeleteCustomer(ctx context.Context, req gen.DeleteCustomerRequestObject) (gen.DeleteCustomerResponseObject, error) {
	return s.Customers.DeleteCustomer(ctx, req)
}

func (s *Server) ListCustomerContacts(ctx context.Context, req gen.ListCustomerContactsRequestObject) (gen.ListCustomerContactsResponseObject, error) {
	return s.Customers.ListCustomerContacts(ctx, req)
}

func (s *Server) CreateCustomerContact(ctx context.Context, req gen.CreateCustomerContactRequestObject) (gen.CreateCustomerContactResponseObject, error) {
	return s.Customers.CreateCustomerContact(ctx, req)
}

func (s *Server) UpdateCustomerContact(ctx context.Context, req gen.UpdateCustomerContactRequestObject) (gen.UpdateCustomerContactResponseObject, error) {
	return s.Customers.UpdateCustomerContact(ctx, req)
}

func (s *Server) DeleteCustomerContact(ctx context.Context, req gen.DeleteCustomerContactRequestObject) (gen.DeleteCustomerContactResponseObject, error) {
	return s.Customers.DeleteCustomerContact(ctx, req)
}

func (s *Server) ListSites(ctx context.Context, req gen.ListSitesRequestObject) (gen.ListSitesResponseObject, error) {
	return s.Sites.ListSites(ctx, req)
}

func (s *Server) CreateSite(ctx context.Context, req gen.CreateSiteRequestObject) (gen.CreateSiteResponseObject, error) {
	return s.Sites.CreateSite(ctx, req)
}

func (s *Server) GetSite(ctx context.Context, req gen.GetSiteRequestObject) (gen.GetSiteResponseObject, error) {
	return s.Sites.GetSite(ctx, req)
}

func (s *Server) UpdateSite(ctx context.Context, req gen.UpdateSiteRequestObject) (gen.UpdateSiteResponseObject, error) {
	return s.Sites.UpdateSite(ctx, req)
}

func (s *Server) DeleteSite(ctx context.Context, req gen.DeleteSiteRequestObject) (gen.DeleteSiteResponseObject, error) {
	return s.Sites.DeleteSite(ctx, req)
}

func (s *Server) ListAssets(ctx context.Context, req gen.ListAssetsRequestObject) (gen.ListAssetsResponseObject, error) {
	return s.Assets.ListAssets(ctx, req)
}

func (s *Server) CreateAsset(ctx context.Context, req gen.CreateAssetRequestObject) (gen.CreateAssetResponseObject, error) {
	return s.Assets.CreateAsset(ctx, req)
}

func (s *Server) GetAsset(ctx context.Context, req gen.GetAssetRequestObject) (gen.GetAssetResponseObject, error) {
	return s.Assets.GetAsset(ctx, req)
}

func (s *Server) UpdateAsset(ctx context.Context, req gen.UpdateAssetRequestObject) (gen.UpdateAssetResponseObject, error) {
	return s.Assets.UpdateAsset(ctx, req)
}

func (s *Server) DeleteAsset(ctx context.Context, req gen.DeleteAssetRequestObject) (gen.DeleteAssetResponseObject, error) {
	return s.Assets.DeleteAsset(ctx, req)
}

func (s *Server) ListWorkOrders(ctx context.Context, req gen.ListWorkOrdersRequestObject) (gen.ListWorkOrdersResponseObject, error) {
	return s.WorkOrders.ListWorkOrders(ctx, req)
}

func (s *Server) CreateWorkOrder(ctx context.Context, req gen.CreateWorkOrderRequestObject) (gen.CreateWorkOrderResponseObject, error) {
	return s.WorkOrders.CreateWorkOrder(ctx, req)
}

func (s *Server) GetWorkOrder(ctx context.Context, req gen.GetWorkOrderRequestObject) (gen.GetWorkOrderResponseObject, error) {
	return s.WorkOrders.GetWorkOrder(ctx, req)
}

func (s *Server) ScheduleWorkOrder(ctx context.Context, req gen.ScheduleWorkOrderRequestObject) (gen.ScheduleWorkOrderResponseObject, error) {
	return s.WorkOrders.ScheduleWorkOrder(ctx, req)
}

func (s *Server) UnscheduleWorkOrder(ctx context.Context, req gen.UnscheduleWorkOrderRequestObject) (gen.UnscheduleWorkOrderResponseObject, error) {
	return s.WorkOrders.UnscheduleWorkOrder(ctx, req)
}

func (s *Server) DispatchWorkOrder(ctx context.Context, req gen.DispatchWorkOrderRequestObject) (gen.DispatchWorkOrderResponseObject, error) {
	return s.WorkOrders.DispatchWorkOrder(ctx, req)
}

func (s *Server) StartWorkOrder(ctx context.Context, req gen.StartWorkOrderRequestObject) (gen.StartWorkOrderResponseObject, error) {
	return s.WorkOrders.StartWorkOrder(ctx, req)
}

func (s *Server) BlockWorkOrder(ctx context.Context, req gen.BlockWorkOrderRequestObject) (gen.BlockWorkOrderResponseObject, error) {
	return s.WorkOrders.BlockWorkOrder(ctx, req)
}

func (s *Server) ResumeWorkOrder(ctx context.Context, req gen.ResumeWorkOrderRequestObject) (gen.ResumeWorkOrderResponseObject, error) {
	return s.WorkOrders.ResumeWorkOrder(ctx, req)
}

func (s *Server) CompleteWorkOrder(ctx context.Context, req gen.CompleteWorkOrderRequestObject) (gen.CompleteWorkOrderResponseObject, error) {
	return s.WorkOrders.CompleteWorkOrder(ctx, req)
}

func (s *Server) CancelWorkOrder(ctx context.Context, req gen.CancelWorkOrderRequestObject) (gen.CancelWorkOrderResponseObject, error) {
	return s.WorkOrders.CancelWorkOrder(ctx, req)
}

func (s *Server) ListWorkOrderNotes(ctx context.Context, req gen.ListWorkOrderNotesRequestObject) (gen.ListWorkOrderNotesResponseObject, error) {
	return s.WorkOrders.ListWorkOrderNotes(ctx, req)
}

func (s *Server) CreateWorkOrderNote(ctx context.Context, req gen.CreateWorkOrderNoteRequestObject) (gen.CreateWorkOrderNoteResponseObject, error) {
	return s.WorkOrders.CreateWorkOrderNote(ctx, req)
}

func (s *Server) ListAuditEvents(ctx context.Context, req gen.ListAuditEventsRequestObject) (gen.ListAuditEventsResponseObject, error) {
	return s.Audit.ListAuditEvents(ctx, req)
}

// Handler mounts the generated routes on mux with OpsGrid error handling.
//
// routeMW run after the router has matched a route and bound its path
// values, so they can read r.PathValue (e.g. tenancy.ResolveOrg reads
// {orgId}). Middleware wrapped around the returned handler cannot.
func Handler(srv gen.StrictServerInterface, mux *http.ServeMux, log *slog.Logger, routeMW ...gen.MiddlewareFunc) http.Handler {
	strict := gen.NewStrictHandlerWithOptions(srv, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			httpx.WriteError(w, r, log, apperr.Wrap(err, apperr.CodeValidationFailed, "The request is malformed."))
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			httpx.WriteError(w, r, log, err)
		},
	})
	return gen.HandlerWithOptions(strict, gen.StdHTTPServerOptions{
		BaseRouter:  mux,
		Middlewares: routeMW,
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			// Parameter binding failures (bad path/query/header values).
			httpx.WriteError(w, r, log, apperr.Wrap(err, apperr.CodeValidationFailed, "A request parameter is invalid."))
		},
	})
}
