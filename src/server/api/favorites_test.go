package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/wtasg/os-browser/src/server/database"
)

// TestFavoritesLifecycle exercises the full favorites API surface (plan.md
// §15): add (stored in "~/" application form), list, list names, and remove
// by id.
func TestFavoritesLifecycle(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "report.pdf"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "projects"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "projects", "os-browser"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	store := &fakeStore{favorites: []database.Favorite{}}
	ts := newTestServer(t, root, WithDatabase(store))

	// Add a file using the "~/" application-path form.
	resp, body := do(t, http.MethodPost, ts.URL, "/api/favorites", `{"path":"~/report.pdf"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("add status = %d body=%s", resp.StatusCode, body)
	}
	var fav database.Favorite
	if err := json.Unmarshal(body, &fav); err != nil {
		t.Fatal(err)
	}
	if fav.Path != "~/report.pdf" || fav.Name != "report.pdf" || fav.FileType != "file" {
		t.Errorf("favorite = %+v", fav)
	}

	// Add a directory too.
	resp, body = do(t, http.MethodPost, ts.URL, "/api/favorites", `{"path":"~/projects"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("add dir status = %d body=%s", resp.StatusCode, body)
	}
	if err := json.Unmarshal(body, &fav); err != nil {
		t.Fatal(err)
	}
	if fav.Path != "~/projects" || fav.FileType != "directory" {
		t.Errorf("dir favorite = %+v", fav)
	}

	// Re-adding the same path is idempotent (200/201, single row).
	resp, _ = do(t, http.MethodPost, ts.URL, "/api/favorites", `{"path":"~/report.pdf"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("re-add status = %d, want 201", resp.StatusCode)
	}

	// Client-supplied name/file_type are honored when present (plan.md §3).
	resp, body = do(t, http.MethodPost, ts.URL, "/api/favorites",
		`{"path":"~/projects","name":"Projects","file_type":"directory"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("add with fields status = %d body=%s", resp.StatusCode, body)
	}
	if err := json.Unmarshal(body, &fav); err != nil {
		t.Fatal(err)
	}
	if fav.Name != "Projects" || fav.FileType != "directory" {
		t.Errorf("favored fields = %+v", fav)
	}

	// List all favorites.
	resp, body = get(t, ts.URL, "/api/favorites")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d body=%s", resp.StatusCode, body)
	}
	var list []database.Favorite
	if err := json.Unmarshal(body, &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("list len = %d, want 2", len(list))
	}

	// List favorite names (toolbar dropdown).
	resp, body = get(t, ts.URL, "/api/favorites/names")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("names status = %d body=%s", resp.StatusCode, body)
	}
	var names struct {
		Names []string `json:"names"`
	}
	if err := json.Unmarshal(body, &names); err != nil {
		t.Fatal(err)
	}
	if len(names.Names) != 2 {
		t.Fatalf("names = %+v, want 2 entries", names.Names)
	}

	// Remove by id (body form per plan.md §3; returns the updated list).
	resp, body = do(t, http.MethodDelete, ts.URL, "/api/favorites", `{"id":1}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("delete status = %d, want 200", resp.StatusCode)
	}
	if err := json.Unmarshal(body, &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Errorf("list after delete len = %d, want 1", len(list))
	}
	resp, body = get(t, ts.URL, "/api/favorites")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list after delete = %d", resp.StatusCode)
	}
	if err := json.Unmarshal(body, &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Errorf("list after delete len = %d, want 1", len(list))
	}
}

// TestFavoriteRejectsOutsideRoot proves the "~/" application-path conversion
// is enforced server-side (plan.md §13): absolute paths outside the root are
// never stored.
func TestFavoriteRejectsOutsideRoot(t *testing.T) {
	ts := newTestServer(t, t.TempDir(), WithDatabase(&fakeStore{}))

	cases := []struct{ path, code string }{
		{`{"path":"/etc/passwd"}`, "invalid_path"},
		{`{"path":"../../etc/passwd"}`, "invalid_path"},
	}
	for _, tc := range cases {
		resp, body := do(t, http.MethodPost, ts.URL, "/api/favorites", tc.path)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400 (body=%s)", resp.StatusCode, body)
		}
		e := decodeError(t, body)
		if e.Error.Code != tc.code {
			t.Errorf("code = %q, want %q", e.Error.Code, tc.code)
		}
	}
}

func TestFavoriteRequiresPath(t *testing.T) {
	ts := newTestServer(t, t.TempDir(), WithDatabase(&fakeStore{}))
	resp, body := do(t, http.MethodPost, ts.URL, "/api/favorites", `{}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
	if e := decodeError(t, body); e.Error.Code != "bad_request" {
		t.Errorf("code = %q, want bad_request", e.Error.Code)
	}
}

func TestFavoriteRemoveBadID(t *testing.T) {
	ts := newTestServer(t, t.TempDir(), WithDatabase(&fakeStore{}))
	for _, id := range []string{"abc", "-1", "0"} {
		resp, body := do(t, http.MethodDelete, ts.URL, "/api/favorites", `{"id":`+id+`}`)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("DELETE id=%q status = %d, want 400 (body=%s)", id, resp.StatusCode, body)
		}
	}
}

// TestFavoritesStoreUnavailable asserts favorites degrade cleanly (503) when
// no database store is wired.
func TestFavoritesStoreUnavailable(t *testing.T) {
	ts := newTestServer(t, t.TempDir())
	resp, body := get(t, ts.URL, "/api/favorites")
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (body=%s)", resp.StatusCode, body)
	}
	resp, _ = do(t, http.MethodPost, ts.URL, "/api/favorites", `{"path":"~/a.txt"}`)
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("add status = %d, want 503", resp.StatusCode)
	}
}
