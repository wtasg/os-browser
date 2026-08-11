package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wtasg/os-browser/src/server/filesystem"
	"github.com/wtasg/os-browser/src/server/models"
)

func newTestServer(t *testing.T, root string, opts ...Option) *httptest.Server {
	t.Helper()
	fsys, err := filesystem.New(root)
	if err != nil {
		t.Fatalf("filesystem.New: %v", err)
	}
	all := append([]Option{WithReadLimit(4096)}, opts...)
	s := NewServer(fsys, all...)
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func get(t *testing.T, url, path string) (*http.Response, []byte) {
	t.Helper()
	resp, err := http.Get(url + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, data
}

func decodeError(t *testing.T, body []byte) ErrorResponse {
	t.Helper()
	var e ErrorResponse
	if err := json.Unmarshal(body, &e); err != nil {
		t.Fatalf("decode error: %v (%s)", err, body)
	}
	return e
}

func TestHealth(t *testing.T) {
	ts := newTestServer(t, t.TempDir())
	resp, body := get(t, ts.URL, "/api/health")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var m map[string]string
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatal(err)
	}
	if m["status"] != "ok" {
		t.Errorf("status = %q", m["status"])
	}
}

func TestRoot(t *testing.T) {
	root := t.TempDir()
	ts := newTestServer(t, root)
	resp, body := get(t, ts.URL, "/api/filesystem/root")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var m map[string]string
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatal(err)
	}
	if m["root"] != "/" {
		t.Errorf("root = %q", m["root"])
	}
	if m["absolute_root"] != root {
		t.Errorf("absolute_root = %q, want %q", m["absolute_root"], root)
	}
}

func TestListItems(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t, root)

	resp, body := do(t, http.MethodPost, ts.URL, "/api/filesystem/list", "{}")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	var listing models.DirectoryListing
	if err := json.Unmarshal(body, &listing); err != nil {
		t.Fatal(err)
	}
	if len(listing.Items) != 2 {
		t.Fatalf("items = %d, want 2", len(listing.Items))
	}
	if !strings.Contains(string(body), `"path":"a.txt"`) {
		t.Errorf("listing missing a.txt: %s", body)
	}
}

func TestListNestedPath(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sub", "b.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t, root)

	resp, body := do(t, http.MethodPost, ts.URL, "/api/filesystem/list", `{"path":"sub"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	var listing models.DirectoryListing
	if err := json.Unmarshal(body, &listing); err != nil {
		t.Fatal(err)
	}
	if len(listing.Items) != 1 || listing.Items[0].Name != "b.txt" {
		t.Errorf("nested listing = %+v", listing.Items)
	}
	if listing.Items[0].Path != "sub/b.txt" {
		t.Errorf("item path = %q, want sub/b.txt", listing.Items[0].Path)
	}
}

func TestListTraversalRejected(t *testing.T) {
	ts := newTestServer(t, t.TempDir())
	resp, body := do(t, http.MethodPost, ts.URL, "/api/filesystem/list", `{"path":"../.."}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
	e := decodeError(t, body)
	if e.Error.Code != "invalid_path" {
		t.Errorf("code = %q, want invalid_path (body=%s)", e.Error.Code, body)
	}
}

func TestListNotFound(t *testing.T) {
	ts := newTestServer(t, t.TempDir())
	resp, body := do(t, http.MethodPost, ts.URL, "/api/filesystem/list", `{"path":"missing"}`)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
	e := decodeError(t, body)
	if e.Error.Code != "not_found" {
		t.Errorf("code = %q, want not_found", e.Error.Code)
	}
}

func TestListPagination(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 150; i++ {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("f%03d.txt", i)), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ts := newTestServer(t, root)

	resp, body := do(t, http.MethodPost, ts.URL, "/api/filesystem/list", `{"page_size":50}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var page1 models.DirectoryListing
	if err := json.Unmarshal(body, &page1); err != nil {
		t.Fatal(err)
	}
	if len(page1.Items) != 50 {
		t.Fatalf("page1 items = %d, want 50", len(page1.Items))
	}
	if !page1.HasMore {
		t.Fatal("has_more = false, want true")
	}
	if page1.NextCursor == "" {
		t.Fatal("next_cursor empty")
	}

	resp2, body2 := do(t, http.MethodPost, ts.URL, "/api/filesystem/list",
		`{"page_size":50,"cursor":"`+page1.NextCursor+`"}`)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("page2 status = %d", resp2.StatusCode)
	}
	var page2 models.DirectoryListing
	if err := json.Unmarshal(body2, &page2); err != nil {
		t.Fatal(err)
	}
	if len(page2.Items) != 50 || !page2.HasMore {
		t.Errorf("page2 = %d items, has_more=%v", len(page2.Items), page2.HasMore)
	}
}

func TestListBadPageSize(t *testing.T) {
	ts := newTestServer(t, t.TempDir())
	resp, _ := do(t, http.MethodPost, ts.URL, "/api/filesystem/list", `{"page_size":"abc"}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestStat(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t, root)

	resp, body := get(t, ts.URL, "/api/filesystem/stat?path=a.txt")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	var info models.FileInfo
	if err := json.Unmarshal(body, &info); err != nil {
		t.Fatal(err)
	}
	if info.Path != "a.txt" || info.Type != models.EntryTypeFile {
		t.Errorf("stat = %+v", info)
	}
}

func TestRead(t *testing.T) {
	root := t.TempDir()
	content := "hello world\n"
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t, root)

	resp, body := get(t, ts.URL, "/api/filesystem/read?path=a.txt")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	var rd readResponse
	if err := json.Unmarshal(body, &rd); err != nil {
		t.Fatal(err)
	}
	if rd.Content != content {
		t.Errorf("content = %q, want %q", rd.Content, content)
	}
	if rd.Truncated {
		t.Error("truncated = true for small file")
	}
	if rd.Size != int64(len(content)) {
		t.Errorf("size = %d, want %d", rd.Size, len(content))
	}
}

func TestReadTruncated(t *testing.T) {
	root := t.TempDir()
	big := strings.Repeat("x", 10000)
	if err := os.WriteFile(filepath.Join(root, "big.txt"), []byte(big), 0o644); err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t, root)

	resp, body := get(t, ts.URL, "/api/filesystem/read?path=big.txt")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	var rd readResponse
	if err := json.Unmarshal(body, &rd); err != nil {
		t.Fatal(err)
	}
	if !rd.Truncated {
		t.Error("truncated = false for 10KiB file with 4KiB limit")
	}
	if len(rd.Content) != 4096 {
		t.Errorf("content length = %d, want 4096", len(rd.Content))
	}
	if rd.Size != 10000 {
		t.Errorf("size = %d, want 10000", rd.Size)
	}
}

func TestReadDirectoryRejected(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t, root)
	resp, body := get(t, ts.URL, "/api/filesystem/read?path=sub")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body=%s)", resp.StatusCode, body)
	}
	e := decodeError(t, body)
	if e.Error.Code != "bad_request" {
		t.Errorf("code = %q, want bad_request", e.Error.Code)
	}
}

func TestRawContentType(t *testing.T) {
	root := t.TempDir()
	content := "hello raw\n"
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t, root)

	resp, body := get(t, ts.URL, "/api/filesystem/raw?path=a.txt")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if cd := resp.Header.Get("Content-Disposition"); cd != "inline" {
		t.Errorf("Content-Disposition = %q, want inline", cd)
	}
	if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", got)
	}
	if string(body) != content {
		t.Errorf("body = %q, want %q", body, content)
	}
}

func TestRawPreviewContentTypes(t *testing.T) {
	root := t.TempDir()
	cases := map[string]string{
		"doc.pdf":      "application/pdf",
		"img.png":      "image/png",
		"photo.jpg":    "image/jpeg",
		"photo.jpeg":   "image/jpeg",
		"readme.md":    "text/markdown; charset=utf-8",
		"data.unknown": "application/octet-stream",
	}
	for name := range cases {
		if err := os.WriteFile(filepath.Join(root, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ts := newTestServer(t, root)

	for name, want := range cases {
		resp, _ := get(t, ts.URL, "/api/filesystem/raw?path="+name)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s status = %d", name, resp.StatusCode)
		}
		if ct := resp.Header.Get("Content-Type"); ct != want {
			t.Errorf("%s Content-Type = %q, want %q", name, ct, want)
		}
	}
}

func TestRawSvgHardened(t *testing.T) {
	root := t.TempDir()
	svg := `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script><rect width="1" height="1"/></svg>`
	if err := os.WriteFile(filepath.Join(root, "icon.svg"), []byte(svg), 0o644); err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t, root)

	resp, body := get(t, ts.URL, "/api/filesystem/raw?path=icon.svg")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "image/svg+xml" {
		t.Errorf("Content-Type = %q", ct)
	}
	csp := resp.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "default-src 'none'") || !strings.Contains(csp, "script-src 'none'") {
		t.Errorf("SVG CSP = %q, want script blocking (body=%s)", csp, body)
	}
	if string(body) != svg {
		t.Errorf("body = %q, want %q", body, svg)
	}
}

func TestRawNotFound(t *testing.T) {
	ts := newTestServer(t, t.TempDir())
	resp, body := get(t, ts.URL, "/api/filesystem/raw?path=missing.png")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 (body=%s)", resp.StatusCode, body)
	}
	e := decodeError(t, body)
	if e.Error.Code != "not_found" {
		t.Errorf("code = %q, want not_found", e.Error.Code)
	}
}

func TestRawDirectoryRejected(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t, root)
	resp, body := get(t, ts.URL, "/api/filesystem/raw?path=sub")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body=%s)", resp.StatusCode, body)
	}
	e := decodeError(t, body)
	if e.Error.Code != "bad_request" {
		t.Errorf("code = %q, want bad_request", e.Error.Code)
	}
}

func TestSearch(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "report.txt"), []byte("quarterly numbers\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "notes.md"), []byte("random\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t, root)

	resp, body := do(t, http.MethodPost, ts.URL, "/api/filesystem/search", `{"query":"report"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	var sr searchResponse
	if err := json.Unmarshal(body, &sr); err != nil {
		t.Fatal(err)
	}
	if len(sr.Results) != 1 || sr.Results[0].Name != "report.txt" {
		t.Errorf("results = %+v", sr.Results)
	}
}

func TestTextSearch(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("hello world\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "b.md"), []byte("nothing\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t, root)

	resp, body := do(t, http.MethodPost, ts.URL, "/api/filesystem/text-search", `{"query":"world"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	var sr searchResponse
	if err := json.Unmarshal(body, &sr); err != nil {
		t.Fatal(err)
	}
	if len(sr.Results) != 1 || sr.Results[0].Path != "/a.txt" || sr.Results[0].LineText != "hello world" {
		t.Errorf("results = %+v", sr.Results)
	}
}

func TestSearchQueryRequired(t *testing.T) {
	ts := newTestServer(t, t.TempDir())
	resp, body := do(t, http.MethodPost, ts.URL, "/api/filesystem/search", `{}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
	e := decodeError(t, body)
	if e.Error.Code != "bad_request" {
		t.Errorf("code = %q, want bad_request", e.Error.Code)
	}
}

func TestSearchTraversalRoot(t *testing.T) {
	ts := newTestServer(t, t.TempDir())
	resp, body := do(t, http.MethodPost, ts.URL, "/api/filesystem/search", `{"query":"x","root":".."}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
	e := decodeError(t, body)
	if e.Error.Code != "invalid_path" {
		t.Errorf("code = %q, want invalid_path (body=%s)", e.Error.Code, body)
	}
}

func TestCORSPreflight(t *testing.T) {
	ts := newTestServer(t, t.TempDir())
	req, err := http.NewRequest(http.MethodOptions, ts.URL+"/api/health", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", "http://localhost:25002")
	req.Header.Set("Access-Control-Request-Method", "GET")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:25002" {
		t.Errorf("allow-origin = %q", got)
	}
	if got := resp.Header.Get("Access-Control-Allow-Methods"); !strings.Contains(got, "GET") {
		t.Errorf("allow-methods = %q", got)
	}
}

func TestCORSDisallowedOrigin(t *testing.T) {
	ts := newTestServer(t, t.TempDir())
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/health", nil)
	req.Header.Set("Origin", "http://evil.example")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("allow-origin = %q for disallowed origin", got)
	}
}
