package authn

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Tony5897/opsgrid/internal/platform/config"
)

// Production (__Host-) cookie names — Secure, Path=/, no Domain (ADR-006/013/019).
const (
	SessionCookieName = "__Host-opsgrid_session"
	OIDCCookieName    = "__Host-oidc"
)

const (
	hostPrefix        = "__Host-"
	sessionCookieHTTP = "opsgrid_session"
	oidcCookieHTTP    = "opsgrid_oidc"
)

// CookiePolicy selects session/OIDC cookie names and the Secure flag.
type CookiePolicy struct {
	SessionName string
	OIDCName    string
	Secure      bool
}

// HostSecureCookies is the production policy (__Host- + Secure).
func HostSecureCookies() CookiePolicy {
	return CookiePolicy{
		SessionName: SessionCookieName,
		OIDCName:    OIDCCookieName,
		Secure:      true,
	}
}

// CookiePolicyForOrigin returns HostSecureCookies unless publicOrigin is plain
// http on a loopback host (local Compose / Vite). There it uses names without
// the __Host- prefix and drops Secure: __Host- requires Secure, and several
// browsers refuse Secure cookies on http://localhost, which would leave the
// login callback without its handshake cookie. Any other origin — https, a
// non-loopback http host, or an unparsable value — gets the production policy.
func CookiePolicyForOrigin(publicOrigin string) CookiePolicy {
	if !config.IsLoopbackHTTPOrigin(publicOrigin) {
		return HostSecureCookies()
	}
	return CookiePolicy{
		SessionName: sessionCookieHTTP,
		OIDCName:    oidcCookieHTTP,
		Secure:      false,
	}
}

// Session is a server-side BFF session (ADR-013).
type Session struct {
	IDHash            []byte
	UserID            uuid.UUID
	CreatedAt         time.Time
	LastSeenAt        time.Time
	AbsoluteExpiresAt time.Time
	IdleExpiresAt     time.Time
	RefreshTokenEnc   []byte
	RefreshTokenKeyID string
	IP                *string
	UserAgent         *string
}

// Principal is the authenticated caller attached to the request context.
type Principal struct {
	UserID      uuid.UUID
	SessionHash []byte
}

// NewSessionID returns a 256-bit random session secret and its SHA-256 hash.
// Only the hash is stored; only the secret is placed in the cookie.
func NewSessionID() (raw string, hash []byte, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", nil, err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(raw))
	return raw, sum[:], nil
}

// HashSessionID hashes a cookie value the same way NewSessionID does.
func HashSessionID(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

// Alive reports whether the session is within absolute and idle windows.
func (s Session) Alive(now time.Time) bool {
	return now.Before(s.AbsoluteExpiresAt) && now.Before(s.IdleExpiresAt)
}

// SetSessionCookie writes the session cookie under the given policy.
func SetSessionCookie(w http.ResponseWriter, raw string, maxAge time.Duration, policy CookiePolicy) {
	policy = normalizeCookiePolicy(policy)
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: Secure is false only for loopback http (CookiePolicyForOrigin)
		Name:     policy.SessionName,
		Value:    raw,
		Path:     "/",
		MaxAge:   int(maxAge.Seconds()),
		HttpOnly: true,
		Secure:   policy.Secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearSessionCookie expires the session cookie under the given policy.
func ClearSessionCookie(w http.ResponseWriter, policy CookiePolicy) {
	policy = normalizeCookiePolicy(policy)
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: Secure is false only for loopback http (CookiePolicyForOrigin)
		Name:     policy.SessionName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   policy.Secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// SetOIDCCookie writes the short-lived OIDC handshake cookie.
func SetOIDCCookie(w http.ResponseWriter, value string, maxAge time.Duration, policy CookiePolicy) {
	policy = normalizeCookiePolicy(policy)
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: Secure is false only for loopback http (CookiePolicyForOrigin)
		Name:     policy.OIDCName,
		Value:    value,
		Path:     "/",
		MaxAge:   int(maxAge.Seconds()),
		HttpOnly: true,
		Secure:   policy.Secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearOIDCCookie expires the handshake cookie.
func ClearOIDCCookie(w http.ResponseWriter, policy CookiePolicy) {
	policy = normalizeCookiePolicy(policy)
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: Secure is false only for loopback http (CookiePolicyForOrigin)
		Name:     policy.OIDCName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   policy.Secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// normalizeCookiePolicy fills in the secure default for an incomplete policy
// and forces Secure on any __Host- name, which browsers reject without it.
func normalizeCookiePolicy(p CookiePolicy) CookiePolicy {
	if p.SessionName == "" || p.OIDCName == "" {
		return HostSecureCookies()
	}
	if strings.HasPrefix(p.SessionName, hostPrefix) || strings.HasPrefix(p.OIDCName, hostPrefix) {
		p.Secure = true
	}
	return p
}
