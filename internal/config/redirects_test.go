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
		{"not rooted", map[string]string{"old": "/new"}, "must start with /"},
		{"target not rooted", map[string]string{"/old": "new"}, "must start with /"},
		{"self", map[string]string{"/old/": "/old"}, "redirects to itself"},
		{"chain", map[string]string{"/a": "/b", "/b": "/c"}, "target is redirected too"},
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
