package authn

import (
	"net/url"
	"strings"
	"testing"
)

func TestSanitizeReturnTo(t *testing.T) {
	t.Parallel()
	const origin = "http://localhost:5173"
	cases := []struct {
		in, want string
	}{
		{"", "/"},
		{"/dashboard", "/dashboard"},
		{"/wo/1?tab=notes", "/wo/1?tab=notes"},
		{"/wo/chiller%20inspection?tab=notes", "/wo/chiller%20inspection?tab=notes"},
		{"http://localhost:5173/app", "/app"},
		{"http://localhost:5173/app?x=1", "/app?x=1"},
		{"https://evil.example/phish", "/"},
		{"http://evil.example/", "/"},
		{"//evil.example", "/"},
		{"/\\evil.example", "/"},
		{"/%2F%2Fevil", "/"},
		{"/%5cpath", "/"},
		{"http://localhost:5173/%2fpath", "/"},
		{"http://localhost:5173/%5cpath", "/"},
		{"http://localhost:5173/path%0a", "/"},
		{"/docs/%252fpath", "/docs/%252fpath"},
		{"/", "/"},
		{"http://localhost:5173//evil.example", "/"},
		{"/\tevil", "/"},
		{"javascript:alert(1)", "/"},
		{"/ok://still-bad", "/"},
	}
	for _, tc := range cases {
		if got := sanitizeReturnTo(tc.in, origin); got != tc.want {
			t.Errorf("sanitizeReturnTo(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func FuzzSanitizeReturnTo(f *testing.F) {
	const origin = "http://localhost:5173"
	for _, seed := range []string{
		"//evil.example",
		"/\\evil",
		"http://localhost:5173//evil.example",
		"/%2F%2Fevil",
		"",
		"/",
		"/\x00\r\n\tcontrol",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		got := sanitizeReturnTo(raw, origin)
		if got == "/" {
			return
		}
		if !strings.HasPrefix(got, "/") || len(got) < 2 || got[1] == '/' || got[1] == '\\' {
			t.Fatalf("sanitizeReturnTo(%q) returned unsafe path %q", raw, got)
		}
		u, err := url.Parse(got)
		if err != nil {
			t.Fatalf("sanitizeReturnTo(%q) returned unparsable path %q: %v", raw, got, err)
		}
		if u.IsAbs() || u.Host != "" {
			t.Fatalf("sanitizeReturnTo(%q) returned scheme or host in %q", raw, got)
		}
		if !strings.HasPrefix(u.Path, "/") || (len(u.Path) > 1 && (u.Path[1] == '/' || u.Path[1] == '\\')) {
			t.Fatalf("sanitizeReturnTo(%q) returned unsafe decoded path %q", raw, u.Path)
		}
	})
}
