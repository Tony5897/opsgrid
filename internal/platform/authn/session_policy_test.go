package authn_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/platform/authn"
)

func TestCookiePolicyForOrigin(t *testing.T) {
	t.Parallel()
	cases := []struct {
		origin   string
		insecure bool
	}{
		{"https://app.example.com", false},
		{"HTTPS://app.example.com", false},
		{"https://localhost:8443", false},
		{"http://localhost:8080", true},
		{"http://LOCALHOST:5173", true},
		{"http://opsgrid.localhost", true},
		{"http://127.0.0.1:8080", true},
		{"http://[::1]:8080", true},
		// Plain http anywhere else must never downgrade cookies.
		{"http://opsgrid.example", false},
		{"http://10.0.0.5:8080", false},
		{"http://localhost.example.com", false},
		{"", false},
		{"::not a url", false},
	}
	for _, tc := range cases {
		t.Run(tc.origin, func(t *testing.T) {
			t.Parallel()
			p := authn.CookiePolicyForOrigin(tc.origin)
			if tc.insecure {
				if p.Secure || p.SessionName == authn.SessionCookieName || p.OIDCName == authn.OIDCCookieName {
					t.Fatalf("loopback http should use plain cookie names without Secure: %+v", p)
				}
				return
			}
			if p != authn.HostSecureCookies() {
				t.Fatalf("want __Host- + Secure policy, got %+v", p)
			}
		})
	}
}

// A zero CookiePolicy must mean the same thing to the login handler and the
// session middleware, or one would set a cookie the other never reads.
func TestZeroCookiePolicyDefaultsAgree(t *testing.T) {
	t.Parallel()
	sealer, err := authn.NewSealer(bytes32('z'), "v1")
	if err != nil {
		t.Fatal(err)
	}
	h := authn.Handler(authn.Options{
		Provider:     &fakeOIDC{authURL: "https://idp.example/auth"},
		Sealer:       sealer,
		Log:          discardLog(),
		PublicOrigin: "http://localhost:5173",
	})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/auth/login", nil))
	if c := cookieNamed(rr, authn.OIDCCookieName); c == nil || !c.Secure {
		t.Fatalf("zero policy should set a Secure %s cookie", authn.OIDCCookieName)
	}

	// The middleware, given the same zero policy, reads the __Host- session cookie.
	raw, hash, err := authn.NewSessionID()
	if err != nil {
		t.Fatal(err)
	}
	src := &fakeSessionSource{sess: authn.Session{UserID: uuid.New(), IDHash: hash}}
	var ok bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, ok = authn.PrincipalFromContext(r.Context())
		w.WriteHeader(http.StatusNoContent)
	})
	req := httptest.NewRequest(http.MethodGet, "/v1/x", nil)
	req.AddCookie(&http.Cookie{Name: authn.SessionCookieName, Value: raw})
	authn.Middleware(src, discardLog(), time.Hour, nil, authn.CookiePolicy{})(next).
		ServeHTTP(httptest.NewRecorder(), req)
	if !ok {
		t.Fatalf("zero policy middleware should read the %s cookie", authn.SessionCookieName)
	}
}

// A __Host- cookie without Secure is rejected by browsers, so a policy that
// names one is always written Secure, whatever its Secure field says.
func TestHostPrefixedCookiesAreAlwaysSecure(t *testing.T) {
	t.Parallel()
	p := authn.HostSecureCookies()
	p.Secure = false
	rr := httptest.NewRecorder()
	authn.SetSessionCookie(rr, "v", time.Minute, p)
	authn.SetOIDCCookie(rr, "v", time.Minute, p)
	for _, name := range []string{authn.SessionCookieName, authn.OIDCCookieName} {
		if c := cookieNamed(rr, name); c == nil || !c.Secure {
			t.Fatalf("%s must be Secure", name)
		}
	}
}

func TestCallbackHTMLErrorRedirectsHome(t *testing.T) {
	t.Parallel()
	clk := &clock{t: time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC)}
	h := newTestHandler(t, &fakeOIDC{authURL: "https://idp.example/auth"}, nil, 'p', clk)
	req := httptest.NewRequest(http.MethodGet, "/auth/callback?code=x&state=y", nil)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusFound {
		t.Fatalf("status %d body %s", rr.Code, rr.Body.String())
	}
	if loc := rr.Header().Get("Location"); loc != "http://localhost:5173/?authError=1" {
		t.Fatalf("Location = %q", loc)
	}
	if !oidcCookieCleared(rr) {
		t.Fatal("handshake cookie must be cleared on failure")
	}
	if sessionCookieLive(rr) != nil {
		t.Fatal("failed callback must not set a session cookie")
	}
}

func TestCallbackAPIErrorStaysProblemJSON(t *testing.T) {
	t.Parallel()
	h := newTestHandler(t, &fakeOIDC{}, nil, 'r', nil)
	req := httptest.NewRequest(http.MethodGet, "/auth/callback?code=x&state=y", nil)
	req.Header.Set("Accept", "application/json")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	assertCallbackReject(t, rr, http.StatusUnauthorized, apperr.CodeAuthenticationRequired)
}

func TestLoginSetsInsecureCookieForHTTPOrigin(t *testing.T) {
	t.Parallel()
	h := newTestHandler(t, &fakeOIDC{authURL: "https://idp.example/auth"}, nil, 'q', nil)
	req := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	c := cookieNamed(rr, testCookies().OIDCName)
	if c == nil {
		t.Fatal("missing oidc cookie")
	}
	if c.Secure {
		t.Fatal("http origin cookie must not be Secure")
	}
	if c.Name == authn.OIDCCookieName {
		t.Fatal("http origin must not use __Host- cookie name")
	}
}
