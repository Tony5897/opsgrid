package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/Tony5897/opsgrid/internal/api"
	"github.com/Tony5897/opsgrid/internal/assets"
	"github.com/Tony5897/opsgrid/internal/audit"
	"github.com/Tony5897/opsgrid/internal/customers"
	"github.com/Tony5897/opsgrid/internal/identity"
	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/platform/authn"
	"github.com/Tony5897/opsgrid/internal/platform/clock"
	"github.com/Tony5897/opsgrid/internal/platform/config"
	"github.com/Tony5897/opsgrid/internal/platform/health"
	"github.com/Tony5897/opsgrid/internal/platform/httpx"
	"github.com/Tony5897/opsgrid/internal/platform/webui"
	"github.com/Tony5897/opsgrid/internal/sites"
	"github.com/Tony5897/opsgrid/internal/tenancy"
	"github.com/Tony5897/opsgrid/internal/workorders"
)

// RunAPI runs the HTTP API (which also serves the SPA) until ctx is
// cancelled, then shuts down gracefully:
//
//	readiness=false → stop accepting, drain in-flight requests (bounded)
//	→ stop internal server → close Redis/PostgreSQL → flush telemetry.
func RunAPI(ctx context.Context) (err error) {
	rt, err := newRuntime(ctx, config.RoleAPI)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, rt.close(ctx)) }()

	rt.health = health.New(2*time.Second, rt.baseChecks(false)...)

	public, err := rt.publicHandler()
	if err != nil {
		return err
	}
	publicSrv := httpx.NewServer(ctx, httpx.ServerOptions{
		Addr:              rt.cfg.HTTP.Addr,
		Handler:           public,
		ReadHeaderTimeout: rt.cfg.HTTP.ReadHeaderTimeout,
		ReadTimeout:       rt.cfg.HTTP.ReadTimeout,
		WriteTimeout:      rt.cfg.HTTP.WriteTimeout,
		IdleTimeout:       rt.cfg.HTTP.IdleTimeout,
		Logger:            rt.log,
	})
	return rt.serveWithInternal(ctx, publicSrv)
}

// serveWithInternal runs the internal health server for the whole process
// lifetime and the public server until ctx is cancelled. Readiness flips to
// false the moment shutdown begins, so load balancers stop routing first.
func (rt *runtime) serveWithInternal(ctx context.Context, public *http.Server) error {
	internalSrv := httpx.NewServer(ctx, httpx.ServerOptions{
		Addr:              rt.cfg.HTTP.InternalAddr,
		Handler:           rt.health.Mux(),
		ReadHeaderTimeout: 2 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      5 * time.Second,
		IdleTimeout:       30 * time.Second,
		Logger:            rt.log,
	})
	internalCtx, stopInternal := context.WithCancel(context.WithoutCancel(ctx))
	defer stopInternal()
	internalErr := make(chan error, 1)
	go func() { internalErr <- httpx.Serve(internalCtx, internalSrv, 5*time.Second, rt.log) }()

	stopReadiness := context.AfterFunc(ctx, func() {
		rt.health.SetReady(false)
		rt.log.Info("shutdown signal received; readiness disabled")
	})
	defer stopReadiness()

	var err error
	if public != nil {
		err = httpx.Serve(ctx, public, rt.cfg.HTTP.ShutdownTimeout, rt.log)
	} else {
		<-ctx.Done()
	}
	stopInternal()
	return errors.Join(err, <-internalErr)
}

// publicHandler builds the public route table and middleware pipeline.
//
// Pipeline (outermost first): request ID → OTel span → access log → panic
// recovery → security headers → body limit → CSRF → session authn →
// require-auth (except /v1/meta) → org resolution (G1) → routes.
// Rate limiting arrives later (G9).
func (rt *runtime) publicHandler() (http.Handler, error) {
	csrf, err := httpx.CSRFWith(rt.log, httpx.CSRFOptions{
		TrustedOrigins: trustedOrigins(rt.cfg),
		SkipPaths:      []string{"/auth/backchannel-logout"},
	})
	if err != nil {
		return nil, err
	}

	sealer, err := authn.NewSealer(rt.cfg.Session.EncryptionKey, rt.cfg.Session.EncryptionKeyID)
	if err != nil {
		return nil, fmt.Errorf("session sealer: %w", err)
	}
	// Lazy IdP discovery: API boots without Keycloak (failure matrix).
	provider, err := authn.NewProvider(authn.OIDCConfig{
		IssuerURL:    rt.cfg.OIDC.IssuerURL,
		ProviderURL:  rt.cfg.OIDC.ProviderURL,
		ClientID:     rt.cfg.OIDC.ClientID,
		ClientSecret: rt.cfg.OIDC.ClientSecret,
		RedirectURL:  rt.cfg.OIDC.RedirectURL,
	})
	if err != nil {
		return nil, fmt.Errorf("oidc provider: %w", err)
	}
	store := authn.NewStore(rt.db)
	cookies := authn.CookiePolicyForOrigin(rt.cfg.HTTP.PublicOrigin)
	if !cookies.Secure {
		rt.log.Warn("session cookies without __Host-/Secure for loopback http origin", "public_origin", rt.cfg.HTTP.PublicOrigin)
	}
	authHandler := authn.Handler(authn.Options{
		Provider:     provider,
		Store:        store,
		Sealer:       sealer,
		Log:          rt.log,
		PublicOrigin: rt.cfg.HTTP.PublicOrigin,
		Cookies:      cookies,
		AbsoluteTTL:  rt.cfg.Session.AbsoluteTTL,
		IdleTTL:      rt.cfg.Session.IdleTTL,
	})
	sessionMW := authn.Middleware(store, rt.log, rt.cfg.Session.IdleTTL, nil, cookies)

	apiMux := http.NewServeMux()
	// Unknown /v1 routes answer with a problem document, never the SPA.
	apiMux.HandleFunc("/v1/", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, rt.log, apperr.New(apperr.CodeResourceNotFound, "No such API route."))
	})
	tenancySvc := tenancy.New(rt.db)
	cursorSecret := rt.cfg.Session.EncryptionKey
	clk := clock.Real{}
	routes := api.Handler(&api.Server{
		Identity:   identity.New(rt.db),
		Tenancy:    tenancySvc,
		Customers:  customers.NewHandler(customers.New(rt.db, clk, cursorSecret)),
		Sites:      sites.NewHandler(sites.New(rt.db, clk, cursorSecret)),
		Assets:     assets.NewHandler(assets.New(rt.db, clk, cursorSecret)),
		WorkOrders: workorders.NewHandler(workorders.New(rt.db, clk, cursorSecret)),
		Audit:      audit.NewHandler(audit.NewService(rt.db, cursorSecret)),
	}, apiMux, rt.log,
		// Runs after route matching so {orgId} is bound; see api.Handler.
		tenancy.ResolveOrg(tenancySvc, rt.log),
	)

	apiChain := httpx.Chain(routes,
		httpx.SecurityHeaders(rt.cfg.IsProduction(), ""),
		httpx.MaxBytes(rt.cfg.HTTP.MaxBodyBytes),
		csrf,
		sessionMW,
		authn.RequireAuth(rt.log),
	)
	authChain := httpx.Chain(authHandler,
		httpx.SecurityHeaders(rt.cfg.IsProduction(), ""),
		httpx.MaxBytes(rt.cfg.HTTP.MaxBodyBytes),
		csrf,
	)
	spa := httpx.Chain(webui.Handler("/v1/", "/auth/"),
		httpx.SecurityHeaders(rt.cfg.IsProduction(), webui.CSP(nil, nil)),
	)

	root := http.NewServeMux()
	root.Handle("/auth/", authChain)
	root.Handle("/v1/", apiChain)
	root.Handle("/", spa)

	return httpx.Chain(root,
		httpx.RequestID(false),
		func(next http.Handler) http.Handler {
			return otelhttp.NewHandler(next, "http.server",
				otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
					if r.Pattern != "" {
						return r.Pattern
					}
					return r.Method + " unmatched"
				}))
		},
		httpx.AccessLog(rt.log),
		httpx.Recover(rt.log),
	), nil
}

// trustedOrigins returns origins allowed to send cross-origin unsafe
// requests. In development the Vite dev server proxies to the API, so its
// origin is trusted; in production the SPA is same-origin (ADR-020) and none
// are needed.
func trustedOrigins(cfg config.Config) []string {
	if cfg.IsProduction() {
		return nil
	}
	return []string{cfg.HTTP.PublicOrigin}
}
