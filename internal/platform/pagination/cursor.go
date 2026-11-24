package pagination

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
)

// Payload is the opaque keyset-cursor body. SortKeyValues holds the tie-break
// sort column values for the last row; ID is that row's UUID; SortSpec names
// the allowlisted sort used when the cursor was minted.
type Payload struct {
	SortKeyValues []any  `json:"sortKeyValues"`
	ID            string `json:"id"`
	SortSpec      string `json:"sortSpec"`
}

var (
	errTampered = errors.New("pagination: cursor tampered or invalid")
	errSecret   = errors.New("pagination: secret must be non-empty")
)

// Encode serializes p as JSON, HMACs it with secret, and returns a base64url
// token of the form payload.mac (both segments RawURLEncoding).
func Encode(secret []byte, p Payload) (string, error) {
	if len(secret) == 0 {
		return "", errSecret
	}
	body, err := json.Marshal(p)
	if err != nil {
		return "", fmt.Errorf("pagination: marshal payload: %w", err)
	}
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(body)
	sig := mac.Sum(nil)
	return base64.RawURLEncoding.EncodeToString(body) + "." +
		base64.RawURLEncoding.EncodeToString(sig), nil
}

// Decode verifies the HMAC and returns the payload. Tampering or malformed
// tokens return an error.
func Decode(secret []byte, cursor string) (Payload, error) {
	var zero Payload
	if len(secret) == 0 {
		return zero, errSecret
	}
	payloadB64, sigB64, ok := cutDot(cursor)
	if !ok {
		return zero, errTampered
	}
	body, err := base64.RawURLEncoding.DecodeString(payloadB64)
	if err != nil {
		return zero, errTampered
	}
	sig, err := base64.RawURLEncoding.DecodeString(sigB64)
	if err != nil {
		return zero, errTampered
	}
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(body)
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return zero, errTampered
	}
	var p Payload
	if err := json.Unmarshal(body, &p); err != nil {
		return zero, errTampered
	}
	return p, nil
}

func cutDot(s string) (before, after string, ok bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			return s[:i], s[i+1:], true
		}
	}
	return "", "", false
}

const (
	defaultLimit = 50
	maxLimit     = 100
)

// ClampLimit returns a page size in [1, 100], defaulting to 50.
func ClampLimit(limit *int) int {
	if limit == nil || *limit <= 0 {
		return defaultLimit
	}
	if *limit > maxLimit {
		return maxLimit
	}
	return *limit
}

// ParseCursor decodes an optional cursor. Empty/nil returns a zero Payload.
func ParseCursor(secret []byte, cursor *string) (Payload, error) {
	if cursor == nil || *cursor == "" {
		return Payload{}, nil
	}
	p, err := Decode(secret, *cursor)
	if err != nil {
		return Payload{}, fmt.Errorf("%w", err)
	}
	return p, nil
}
