package config

import (
	"strings"
	"testing"
)

func TestValidateRedirects(t *testing.T) {
	for _, tc := range []struct {
		name      string
		redirects map[string]string
		wantErr   string
	}{
		{"ok", map[string]string{"/old": "/new", "/gone/": "/"}, ""},
		{"not rooted", map[string]string{"old": "/new"}, "single /"},
		{"target not rooted", map[string]string{"/old": "new"}, "single /"},
		{"self", map[string]string{"/old/": "/old"}, "redirects to itself"},
		{"chain", map[string]string{"/a": "/b", "/b": "/c"}, "target is redirected too"},
		{"chain through trailing slash", map[string]string{"/a": "/b/", "/b": "/c"}, "target is redirected too"},
		{"protocol-relative target", map[string]string{"/old": "//evil.example"}, "single /"},
		{"backslash target", map[string]string{"/old": "/\\evil.example"}, "single /"},
		{"key with query", map[string]string{"/old?x=1": "/new"}, "can't contain ? or #"},
		{"same key twice", map[string]string{"/old": "/new", "/old/": "/new"}, "same path"},
		{"self through fragment", map[string]string{"/old": "/old#top"}, "redirects to itself"},
		{"fragment target ok", map[string]string{"/old": "/new#top"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := (&Config{Redirects: tc.redirects}).ValidateRedirects()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("err = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}
