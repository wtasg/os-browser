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
// exists". It proves that no verb on any filesystem route mutates the tree:
// write-intent verbs are rejected outright, and the body-carrying read
// endpoints (POST list/search, §14) return successfully without touching a
// file.
func TestNoDestructiveFilesystemRoutes(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target.txt")
	if err := os.WriteFile(target, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t, root)

	allEndpoints := []string{
		"/api/filesystem/root",
		"/api/filesystem/list",
		"/api/filesystem/stat",
		"/api/filesystem/read",
		"/api/filesystem/raw",
		"/api/filesystem/search",
		"/api/filesystem/text-search",
	}
	// POST is the verb for body-carrying read requests on list/search; on the
	// remaining read-only endpoints it is not registered and must be rejected.
	postBodyEndpoints := map[string]bool{
		"/api/filesystem/list":        true,
		"/api/filesystem/search":      true,
		"/api/filesystem/text-search": true,
	}
	body := `{"path":"target.txt","content":"pwned"}`

	for _, ep := range allEndpoints {
		for _, m := range []string{http.MethodPut, http.MethodPatch, http.MethodDelete} {
			resp, respBody := do(t, m, ts.URL, ep, body)
			if resp.StatusCode < 400 {
				t.Errorf("%s %s = %d (body=%s): write-intent verb must be rejected",
					m, ep, resp.StatusCode, respBody)
			}
		}
		if !postBodyEndpoints[ep] {
			resp, respBody := do(t, http.MethodPost, ts.URL, ep, body)
			if resp.StatusCode < 400 {
				t.Errorf("POST %s = %d (body=%s): must be rejected", ep, resp.StatusCode, respBody)
			}
		}
	}

	// Body-carrying POSTs on the read endpoints must succeed without touching
	// the tree.
	validBodies := map[string]string{
		"/api/filesystem/list":        `{}`,
		"/api/filesystem/search":      `{"query":"target","root":""}`,
		"/api/filesystem/text-search": `{"query":"target","root":""}`,
	}
	for _, ep := range []string{
		"/api/filesystem/list",
		"/api/filesystem/search",
		"/api/filesystem/text-search",
	} {
		resp, respBody := do(t, http.MethodPost, ts.URL, ep, validBodies[ep])
		if resp.StatusCode != http.StatusOK {
			t.Errorf("POST %s = %d (body=%s), want 200", ep, resp.StatusCode, respBody)
		}
	}

	// The read-only contract still holds: GET on a body-carrying route is not
	// registered and must fail (falling through to the structured 404), and
	// the tree is unchanged.
	resp, _ := get(t, ts.URL, "/api/filesystem/list")
	if resp.StatusCode < 400 {
		t.Errorf("GET /api/filesystem/list = %d, want >= 400", resp.StatusCode)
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

// TestReadOnlyVerbsOnly asserts the filesystem route surface is exactly the
// read-only verb set — pure-GET endpoints serve GET/HEAD, body-carrying
// endpoints serve POST — and no write-oriented route was ever registered.
func TestReadOnlyVerbsOnly(t *testing.T) {
	root := t.TempDir()
	ts := newTestServer(t, root)

	pureGet := []string{
		"/api/filesystem/root",
		"/api/filesystem/stat",
		"/api/filesystem/read",
		"/api/filesystem/raw",
	}
	bodyPost := []string{
		"/api/filesystem/list",
		"/api/filesystem/search",
		"/api/filesystem/text-search",
	}
	for _, ep := range pureGet {
		for _, m := range []string{http.MethodGet, http.MethodHead} {
			resp, _ := do(t, m, ts.URL, ep, "")
			if resp.StatusCode == http.StatusMethodNotAllowed {
				t.Errorf("%s %s not served, want read-only route", m, ep)
			}
		}
	}
	for _, ep := range bodyPost {
		resp, _ := do(t, http.MethodPost, ts.URL, ep, "{}")
		if resp.StatusCode == http.StatusMethodNotAllowed {
			t.Errorf("POST %s not served, want body-carrying read route", ep)
		}
	}
	for _, ep := range append(append([]string{}, pureGet...), bodyPost...) {
		for _, m := range []string{http.MethodPut, http.MethodPatch, http.MethodDelete} {
			resp, _ := do(t, m, ts.URL, ep, "")
			if resp.StatusCode < 400 {
				t.Errorf("%s %s = %d: write-intent verb must be rejected", m, ep, resp.StatusCode)
			}
		}
	}
}

// TestErrorBodiesAreStructured guards the JSON error contract: every failure
// path returns {error: {code, message}} rather than empty/HTML bodies.
func TestErrorBodiesAreStructured(t *testing.T) {
	ts := newTestServer(t, t.TempDir())

	for _, tc := range []struct {
		method, path, body string
	}{
		{http.MethodPost, "/api/filesystem/list", `{"path":"../escape"}`},
		{http.MethodGet, "/api/filesystem/stat?path=missing.txt", ""},
		{http.MethodGet, "/api/filesystem/read?path=missing.txt", ""},
		{http.MethodPost, "/api/filesystem/list", `{"page_size":"abc"}`},
		{http.MethodGet, "/nope", ""},
	} {
		resp, body := do(t, tc.method, ts.URL, tc.path, tc.body)
		if resp.StatusCode >= 200 && resp.StatusCode < 400 {
			t.Errorf("%s %s = %d, want error status", tc.method, tc.path, resp.StatusCode)
			continue
		}
		if !strings.Contains(string(body), `"code"`) || !strings.Contains(string(body), `"message"`) {
			t.Errorf("%s %s body not structured JSON error: %s", tc.method, tc.path, body)
		}
	}
}
