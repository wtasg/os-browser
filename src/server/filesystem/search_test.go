package filesystem

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wtasg/os-browser/src/server/models"
)

func buildSearchRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	dirs := []string{"Documents", "src", "src/pkg"}
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatalf("MkdirAll %s: %v", d, err)
		}
	}

	files := map[string]string{
		"Documents/report.pdf": "binary-ish",
		"Documents/notes.txt":  "first line\nsecond line\nTODO fix me\n",
		"src/main.go":          "package main\nfunc main() { // TODO\n}\n",
		"src/pkg/util.go":      "// TODO helper\npackage pkg\n",
		"README.md":            "TODO readme line\n",
	}
	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatalf("WriteFile %s: %v", name, err)
		}
	}
	return root
}

func newSearchFS(t *testing.T) *LinuxFilesystem {
	t.Helper()
	fs, err := New(buildSearchRoot(t))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return fs
}

func TestFilenameSearchFindsMatches(t *testing.T) {
	fs := newSearchFS(t)
	ctx := context.Background()

	res, err := fs.Search(ctx, models.SearchOptions{Query: "report"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res) != 1 || res[0].Path != "/Documents/report.pdf" {
		t.Errorf("report results = %+v", res)
	}
	if res[0].Type != models.EntryTypeFile {
		t.Errorf("report type = %q, want file", res[0].Type)
	}

	res, err = fs.Search(ctx, models.SearchOptions{Query: "main"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res) != 1 || res[0].Name != "main.go" {
		t.Errorf("main results = %+v", res)
	}

	res, err = fs.Search(ctx, models.SearchOptions{Query: "Document"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res) != 3 {
		t.Errorf("Document results = %d, want 3 (dir + 2 files under /Documents)", len(res))
	}
	hasDir := false
	for _, r := range res {
		if !strings.Contains(r.Path, "Document") {
			t.Errorf("result path %q does not contain query", r.Path)
		}
		if r.Type == models.EntryTypeDirectory {
			hasDir = true
		}
	}
	if !hasDir {
		t.Error("expected the Documents directory in results")
	}
}

func TestFilenameSearchFromSubRoot(t *testing.T) {
	fs := newSearchFS(t)
	ctx := context.Background()

	res, err := fs.Search(ctx, models.SearchOptions{Query: "util", Root: "src"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("results = %d, want 1", len(res))
	}
	if res[0].Path != "src/pkg/util.go" {
		t.Errorf("path = %q, want src/pkg/util.go", res[0].Path)
	}
}

func TestFilenameSearchMaxResults(t *testing.T) {
	fs := newSearchFS(t)
	ctx := context.Background()

	res, err := fs.Search(ctx, models.SearchOptions{Query: "TODO", MaxResults: 2})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res) > 2 {
		t.Errorf("got %d results, want max 2", len(res))
	}
}

func TestFilenameSearchDoesNotFollowSymlinksOut(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(outside, "secret_target.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "outside_link")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	fs, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := context.Background()

	res, err := fs.Search(ctx, models.SearchOptions{Query: "secret_target"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	for _, r := range res {
		if strings.Contains(r.AbsolutePath, outside) {
			t.Errorf("result leaked outside root: %+v", r)
		}
	}
	if len(res) != 0 {
		t.Errorf("expected no results from symlinked-out dir, got %+v", res)
	}
}

func TestTextSearchFindsLines(t *testing.T) {
	fs := newSearchFS(t)
	ctx := context.Background()

	res, err := fs.Search(ctx, models.SearchOptions{Query: "TODO", TextSearch: true})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}

	found := map[string]models.SearchResult{}
	for _, r := range res {
		found[r.Path] = r
	}

	notes, ok := found["/Documents/notes.txt"]
	if !ok {
		t.Fatalf("notes.txt not found in %+v", found)
	}
	if notes.Line != 3 {
		t.Errorf("notes.txt line = %d, want 3", notes.Line)
	}
	if notes.LineText != "TODO fix me" {
		t.Errorf("notes.txt lineText = %q", notes.LineText)
	}

	main, ok := found["/src/main.go"]
	if !ok {
		t.Fatalf("main.go not found in %+v", found)
	}
	if main.Line != 2 {
		t.Errorf("main.go line = %d, want 2", main.Line)
	}
}

func TestTextSearchSkipsBinaryAndInvalidEncoding(t *testing.T) {
	root := t.TempDir()
	evil := filepath.Join(root, "evil.txt")
	if err := os.WriteFile(evil, []byte("good\n\x00TODO\x00bad\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	badUTF8 := filepath.Join(root, "bad.md")
	if err := os.WriteFile(badUTF8, []byte("\xff\xfeTODO"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	noExt := filepath.Join(root, "noext")
	if err := os.WriteFile(noExt, []byte("TODO\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	fs, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := context.Background()

	res, err := fs.Search(ctx, models.SearchOptions{Query: "TODO", TextSearch: true})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res) != 0 {
		t.Errorf("expected no results, got %+v", res)
	}
}

func TestTextSearchSkipsUnreadable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root; permission checks are bypassed")
	}

	root := t.TempDir()
	locked := filepath.Join(root, "locked.txt")
	if err := os.WriteFile(locked, []byte("TODO\n"), 0o000); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	fs, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	res, err := fs.Search(context.Background(), models.SearchOptions{Query: "TODO", TextSearch: true})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res) != 0 {
		t.Errorf("expected unreadable file to be skipped, got %+v", res)
	}
}

func TestTextSearchBoundedByFileBytes(t *testing.T) {
	root := t.TempDir()

	big := filepath.Join(root, "big.txt")
	filler := strings.Repeat("a\n", 100000)
	if err := os.WriteFile(big, []byte(filler+"TODO beyond cap\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	small := filepath.Join(root, "small.txt")
	if err := os.WriteFile(small, []byte("TODO within cap\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	fs, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	res, err := fs.Search(context.Background(), models.SearchOptions{Query: "TODO", TextSearch: true, MaxFileBytes: 1024})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("results = %d, want only the small file (big file match is beyond the byte cap)", len(res))
	}
	if res[0].Path != "/small.txt" {
		t.Errorf("result = %+v", res[0])
	}
}

func TestTextSearchMaxResults(t *testing.T) {
	fs := newSearchFS(t)
	ctx := context.Background()

	res, err := fs.Search(ctx, models.SearchOptions{Query: "TODO", TextSearch: true, MaxResults: 2})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res) > 2 {
		t.Errorf("got %d results, want max 2", len(res))
	}
}

func TestSearchEmptyQuery(t *testing.T) {
	fs := newSearchFS(t)

	if _, err := fs.Search(context.Background(), models.SearchOptions{Query: "  "}); err == nil {
		t.Error("expected error for empty query")
	}
	if _, err := fs.Search(context.Background(), models.SearchOptions{TextSearch: true}); err == nil {
		t.Error("expected error for empty text query")
	}
}

func TestSearchMissingStartDir(t *testing.T) {
	fs := newSearchFS(t)

	if _, err := fs.Search(context.Background(), models.SearchOptions{Query: "x", Root: "nope"}); err == nil {
		t.Error("expected error for missing start dir")
	}
}

func TestSearchCancelledContext(t *testing.T) {
	fs := newSearchFS(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := fs.Search(ctx, models.SearchOptions{Query: "x"}); err == nil {
		t.Error("expected context error for cancelled search")
	}
	if _, err := fs.Search(ctx, models.SearchOptions{Query: "x", TextSearch: true}); err == nil {
		t.Error("expected context error for cancelled text search")
	}
}
