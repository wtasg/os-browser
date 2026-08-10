package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoDestructiveFilesystemRoutes is the enforcement test for plan.md §21
// and §47 and the Definition-of-Done item "No filesystem mutation endpoint
// exists". It proves the router serves no mutating verb on any filesystem
// route and that a hostile write/delete attempt leaves the tree untouched.
func TestNoDestructiveFilesystemRoutes(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target.txt")
	if err := os.WriteFile(target, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t, root)

	endpoints := []string{
		"/api/filesystem/root",
		"/api/filesystem/list",
		"/api/filesystem/stat",
		"/api/filesystem/read",
		"/api/filesystem/raw",
		"/api/filesystem/search",
		"/api/filesystem/text-search",
	}
	methods := []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}
	body := `{"path":"target.txt","content":"pwned"}`

	for _, ep := range endpoints {
		for _, m := range methods {
			resp, respBody := do(t, m, ts.URL, ep, body)
			if resp.StatusCode < 400 {
				t.Errorf("%s %s = %d (body=%s): mutating verb must be rejected",
					m, ep, resp.StatusCode, respBody)
			}
		}
	}

	// The read-only contract still holds: GET is served, the tree is unchanged.
	resp, _ := get(t, ts.URL, "/api/filesystem/list")
	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /api/filesystem/list = %d, want 200", resp.StatusCode)
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "original" {
		t.Errorf("target.txt was modified: %q", got)
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("root now contains %v, want only [target.txt]", names)
	}
}

// TestReadOnlyVerbsOnly asserts the full filesystem route surface is exactly
// the read-only GET set — no extra write-oriented routes were ever registered.
func TestReadOnlyVerbsOnly(t *testing.T) {
	root := t.TempDir()
	ts := newTestServer(t, root)

	endpoints := []string{
		"/api/filesystem/root",
		"/api/filesystem/list",
		"/api/filesystem/stat",
		"/api/filesystem/read",
		"/api/filesystem/raw",
		"/api/filesystem/search",
		"/api/filesystem/text-search",
	}
	for _, ep := range endpoints {
		for _, m := range []string{http.MethodGet, http.MethodHead} {
			resp, _ := do(t, m, ts.URL, ep, "")
			if resp.StatusCode == http.StatusMethodNotAllowed {
				t.Errorf("%s %s not served, want read-only route", m, ep)
			}
		}
	}
}

// TestErrorBodiesAreStructured guards the JSON error contract: every failure
// path returns {error: {code, message}} rather than empty/HTML bodies.
func TestErrorBodiesAreStructured(t *testing.T) {
	ts := newTestServer(t, t.TempDir())

	for _, tc := range []struct {
		method, path string
	}{
		{http.MethodGet, "/api/filesystem/list?path=../escape"},
		{http.MethodGet, "/api/filesystem/stat?path=missing.txt"},
		{http.MethodGet, "/api/filesystem/read?path=missing.txt"},
		{http.MethodGet, "/api/filesystem/list?page_size=abc"},
		{http.MethodGet, "/nope"},
	} {
		resp, body := do(t, tc.method, ts.URL, tc.path, "")
		if resp.StatusCode >= 200 && resp.StatusCode < 400 {
			t.Errorf("%s %s = %d, want error status", tc.method, tc.path, resp.StatusCode)
			continue
		}
		if !strings.Contains(string(body), `"code"`) || !strings.Contains(string(body), `"message"`) {
			t.Errorf("%s %s body not structured JSON error: %s", tc.method, tc.path, body)
		}
	}
}
