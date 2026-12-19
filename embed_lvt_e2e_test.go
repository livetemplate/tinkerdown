//go:build !ci

package tinkerdown_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/livetemplate/tinkerdown/internal/config"
	"github.com/livetemplate/tinkerdown/internal/server"
)

// TestEmbedLvt_ServerSideFetchAndInline brings up a fake upstream
// LiveTemplate-style HTTP server, points a tinkerdown page at it via
// an `embed-lvt` block, and verifies that the docs HTML served to the
// browser already contains the upstream wrapper inlined — the
// server-side fetch pre-paint is the design's whole point.
func TestEmbedLvt_ServerSideFetchAndInline(t *testing.T) {
	const upstreamWrapperID = "upstream-wrap-xyz"
	const upstreamMarker = "UPSTREAM_CONTENT_MARKER_42"

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprintf(w, `<!doctype html><html><body><div data-lvt-id=%q><h2>%s</h2></div></body></html>`,
			upstreamWrapperID, upstreamMarker)
	}))
	t.Cleanup(upstream.Close)

	tdDir := authorEmbedFixture(t, upstream.URL)
	tdServer, tdURL := startTinkerdown(t, tdDir)
	_ = tdServer

	htmlContent, consoleLogs := navigateAndCapture(t, tdURL, "/")

	if !strings.Contains(htmlContent, upstreamMarker) {
		t.Logf("HTML (first 4000 chars): %s", firstChars(htmlContent, 4000))
		t.Logf("Console: %v", consoleLogs)
		t.Fatal("expected upstream content inlined in docs HTML")
	}
	// EmbedLvtBlock renames data-lvt-id-pending back to data-lvt-id
	// client-side before connecting, suffixing the original upstream id
	// with the block's unique id so multiple embeds of the same upstream
	// don't collide on LiveTemplate's per-id event delegator.
	if !strings.Contains(htmlContent, fmt.Sprintf(`data-lvt-id="%s-`, upstreamWrapperID)) {
		t.Fatal("expected upstream wrapper id (suffixed with block id) restored client-side")
	}
	if !strings.Contains(htmlContent, `data-block-type="embed-lvt"`) {
		t.Fatal("expected client-discovery container")
	}
}

// TestEmbedLvt_UpstreamUnavailable verifies the unavailable badge
// renders when the upstream cannot be reached, and the rest of the
// page still renders normally.
func TestEmbedLvt_UpstreamUnavailable(t *testing.T) {
	// A server that immediately closes its listener — embed fetch will
	// fail with a connection error.
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	upstreamURL := upstream.URL
	upstream.Close()

	tdDir := authorEmbedFixture(t, upstreamURL)
	_, tdURL := startTinkerdown(t, tdDir)

	htmlContent, _ := navigateAndCapture(t, tdURL, "/")

	if !strings.Contains(htmlContent, "live demo unavailable") {
		t.Logf("HTML (first 3000 chars): %s", firstChars(htmlContent, 3000))
		t.Fatal("expected unavailable badge for unreachable upstream")
	}
	// Page chrome should still render
	if !strings.Contains(htmlContent, "Embedded counter") {
		t.Fatal("expected page title to render despite embed failure")
	}
}

// TestEmbedLvt_PerVisitorFetch verifies each docs request triggers a
// fresh GET to the upstream (so per-visitor session cookies and auth
// flow through). One visitor → one upstream request.
func TestEmbedLvt_PerVisitorFetch(t *testing.T) {
	var hits atomic.Int64
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte(`<div data-lvt-id="x"><p>visit</p></div>`))
	}))
	t.Cleanup(upstream.Close)

	tdDir := authorEmbedFixture(t, upstream.URL)
	_, tdURL := startTinkerdown(t, tdDir)

	// Two HTTP GETs to the docs page → two upstream fetches.
	for i := 0; i < 2; i++ {
		resp, err := http.Get(tdURL + "/")
		if err != nil {
			t.Fatalf("docs GET %d: %v", i, err)
		}
		_ = resp.Body.Close()
	}

	if got := hits.Load(); got != 2 {
		t.Errorf("upstream hit count = %d, want 2", got)
	}
}

// authorEmbedFixture writes a tinkerdown markdown page that embeds the
// given upstream URL. Returns the temp dir tinkerdown should serve from.
func authorEmbedFixture(t *testing.T, upstreamURL string) string {
	t.Helper()
	dir := t.TempDir()
	body := "---\n" +
		"title: \"Embedded counter\"\n" +
		"---\n\n" +
		"# Embedded counter\n\n" +
		"```embed-lvt server=\"" + upstreamURL + "\"\n" +
		"```\n"
	if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// startTinkerdown boots a tinkerdown server from the given content
// directory and returns it plus the test server URL.
func startTinkerdown(t *testing.T, dir string) (*httptest.Server, string) {
	t.Helper()
	cfg, err := config.LoadFromDir(dir)
	if err != nil {
		t.Fatalf("LoadFromDir: %v", err)
	}
	srv := server.NewWithConfig(dir, cfg)
	if err := srv.Discover(); err != nil {
		t.Fatalf("Discover: %v", err)
	}
	handler := server.WithCompression(srv)
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)
	return ts, ts.URL
}

// navigateAndCapture drives chromedp to the given path and returns
// the rendered HTML plus any console logs. Brings up Docker Chrome
// per project convention.
func navigateAndCapture(t *testing.T, baseURL, path string) (string, []string) {
	t.Helper()
	chromeCtx, cleanup := SetupDockerChrome(t, 60*time.Second)
	t.Cleanup(cleanup)

	ctx := chromeCtx.Context
	var consoleLogs []string
	chromedp.ListenTarget(ctx, func(ev interface{}) {
		if ev, ok := ev.(*runtime.EventConsoleAPICalled); ok {
			for _, arg := range ev.Args {
				consoleLogs = append(consoleLogs, fmt.Sprintf("[Console] %s", arg.Value))
			}
		}
	})

	url := ConvertURLForDockerChrome(baseURL)
	t.Logf("Test server URL: %s (Docker: %s) path=%s", baseURL, url, path)

	var htmlContent string
	if err := chromedp.Run(ctx,
		chromedp.Navigate(url+path),
		chromedp.Sleep(2*time.Second),
		chromedp.OuterHTML("html", &htmlContent),
	); err != nil {
		t.Fatalf("chromedp.Run: %v", err)
	}
	return htmlContent, consoleLogs
}

// TestEmbedLvt_FirstVisitSharesOneSession opens a page with two embeds of one
// app in a browser that holds no cookie. Both embeds must run in one session:
// the page gives the browser the session cookie, and each embed's WebSocket
// sends it.
func TestEmbedLvt_FirstVisitSharesOneSession(t *testing.T) {
	var mu sync.Mutex
	var fetches, sockets []string
	sessions := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		sid := ""
		if c, err := r.Cookie("sid"); err == nil {
			sid = c.Value
		}
		if strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			sockets = append(sockets, sid)
			http.Error(w, "no socket in this test", http.StatusBadRequest)
			return
		}
		if r.Header.Get("User-Agent") != "tinkerdown/embed-lvt" {
			http.NotFound(w, r)
			return
		}
		fetches = append(fetches, sid)
		if sid == "" {
			sessions++
			http.SetCookie(w, &http.Cookie{Name: "sid", Value: fmt.Sprintf("s%d", sessions), Path: "/", HttpOnly: true})
		}
		_, _ = w.Write([]byte(`<div data-lvt-id="x"><p>ok</p></div>`))
	}))
	t.Cleanup(upstream.Close)

	dir := t.TempDir()
	block := "```embed-lvt path=\"/apps/counter/\" upstream=\"" + upstream.URL + "\"\n```\n\n"
	page := "---\ntitle: \"Two embeds\"\n---\n\n# Two embeds\n\n" + block + block
	if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}
	_, tdURL := startTinkerdown(t, dir)

	chromeCtx, cleanup := SetupDockerChrome(t, 60*time.Second)
	t.Cleanup(cleanup)
	ctx := chromeCtx.Context

	var consoleLogs []string
	chromedp.ListenTarget(ctx, func(ev interface{}) {
		if ev, ok := ev.(*runtime.EventConsoleAPICalled); ok {
			for _, arg := range ev.Args {
				consoleLogs = append(consoleLogs, string(arg.Value))
			}
		}
	})

	var htmlContent string
	var cookies []*network.Cookie
	err := chromedp.Run(ctx,
		chromedp.Navigate(ConvertURLForDockerChrome(tdURL)+"/"),
		chromedp.Poll(`document.querySelectorAll('.tinkerdown-embed-lvt.unavailable, .tinkerdown-embed-lvt [data-lvt-id]').length >= 2`, nil),
		chromedp.ActionFunc(func(ctx context.Context) error {
			deadline := time.Now().Add(15 * time.Second)
			for time.Now().Before(deadline) {
				mu.Lock()
				n := len(sockets)
				mu.Unlock()
				if n >= 2 {
					return nil
				}
				time.Sleep(100 * time.Millisecond)
			}
			return nil
		}),
		chromedp.OuterHTML("html", &htmlContent),
		chromedp.ActionFunc(func(ctx context.Context) error {
			var err error
			cookies, err = network.GetCookies().Do(ctx)
			return err
		}),
	)
	mu.Lock()
	defer mu.Unlock()
	if err != nil || t.Failed() {
		t.Logf("console: %v", consoleLogs)
		t.Logf("upstream fetches %q, sockets %q", fetches, sockets)
		t.Logf("HTML (first 3000 chars): %s", firstChars(htmlContent, 3000))
	}
	if err != nil {
		t.Fatalf("chromedp.Run: %v", err)
	}

	if want := []string{"", "s1"}; !slices.Equal(fetches, want) {
		t.Errorf("page render sent sid cookies %q to the app, want %q", fetches, want)
	}
	var got string
	for _, c := range cookies {
		if c.Name == "sid" {
			got = c.Value
			if !c.HTTPOnly {
				t.Errorf("browser's sid cookie lost HttpOnly")
			}
		}
	}
	if got != "s1" {
		t.Errorf("browser holds sid=%q after the first visit, want s1 (cookies: %d)", got, len(cookies))
	}
	if len(sockets) < 2 {
		t.Fatalf("app saw %d WebSocket requests, want 2 (console: %v)", len(sockets), consoleLogs)
	}
	for i, sid := range sockets {
		if sid != "s1" {
			t.Errorf("WebSocket %d came with sid=%q, want s1", i+1, sid)
		}
	}
}
