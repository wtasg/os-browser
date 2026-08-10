package filesystem

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/wtasg/os-browser/src/server/models"
)

func newTestFS(t *testing.T) *LinuxFilesystem {
	t.Helper()
	fs, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return fs
}

func TestResolveHappyPath(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "Documents"), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "Documents", "report.pdf"), []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	fs, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	cases := []struct {
		logical string
		want    string
	}{
		{"/", root},
		{"", root},
		{"Documents", filepath.Join(root, "Documents")},
		{"Documents/", filepath.Join(root, "Documents")},
		{"Documents/report.pdf", filepath.Join(root, "Documents", "report.pdf")},
	}
	for _, tc := range cases {
		got, err := fs.resolve(tc.logical)
		if err != nil {
			t.Errorf("resolve(%q): %v", tc.logical, err)
			continue
		}
		if got != tc.want {
			t.Errorf("resolve(%q) = %q, want %q", tc.logical, got, tc.want)
		}
	}
}

func TestResolveRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	fs, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	bad := []string{
		"../etc",
		"../../etc",
		"../../../etc/passwd",
		"/etc/passwd",
		"Documents/../../etc",
		"Documents/..",
		"Documents/.",
		"a//b",
		"a/.b/c",
	}
	for _, p := range bad {
		if _, err := fs.resolve(p); err == nil {
			t.Errorf("resolve(%q): expected error", p)
		}
	}
}

func TestSymlinkEscapeBlocked(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	fs, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if _, err := fs.resolve("escape"); !errors.Is(err, ErrOutsideRoot) {
		t.Errorf("resolve(escape): got %v, want ErrOutsideRoot", err)
	}
	if _, err := fs.Read(context.Background(), "escape/secret.txt"); err == nil {
		t.Error("Read through escaping symlink: expected error")
	}
}

func TestListStatRead(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "Docs"), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "notes.txt"), []byte("hello world"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	fs, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := context.Background()

	listing, err := fs.List(ctx, "/", models.ListOptions{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if listing.HasMore {
		t.Error("List: unexpected HasMore")
	}
	if len(listing.Items) != 2 {
		t.Fatalf("List: got %d items, want 2", len(listing.Items))
	}

	byName := map[string]models.FileInfo{}
	for _, it := range listing.Items {
		byName[it.Name] = it
	}

	dir, ok := byName["Docs"]
	if !ok || dir.Type != models.EntryTypeDirectory {
		t.Errorf("expected Docs directory, got %+v", byName["Docs"])
	}

	file, ok := byName["notes.txt"]
	if !ok || file.Type != models.EntryTypeFile {
		t.Errorf("expected notes.txt file, got %+v", byName["notes.txt"])
	}
	if file.Size != 11 {
		t.Errorf("notes.txt size = %d, want 11", file.Size)
	}
	if file.Path != "/notes.txt" {
		t.Errorf("notes.txt logical path = %q, want /notes.txt", file.Path)
	}

	info, err := fs.Stat(ctx, "notes.txt")
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.Size != 11 {
		t.Errorf("Stat size = %d, want 11", info.Size)
	}

	dirInfo, err := fs.Stat(ctx, "Docs")
	if err != nil {
		t.Fatalf("Stat Docs: %v", err)
	}
	if dirInfo.ChildrenCount == nil || *dirInfo.ChildrenCount != 0 {
		t.Errorf("Docs ChildrenCount = %v, want 0", dirInfo.ChildrenCount)
	}

	rc, err := fs.Read(ctx, "notes.txt")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	data, err := io.ReadAll(rc)
	rc.Close()
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if string(data) != "hello world" {
		t.Errorf("Read content = %q", string(data))
	}

	if _, err := fs.List(ctx, "notes.txt", models.ListOptions{}); !errors.Is(err, ErrNotDirectory) {
		t.Errorf("List on file: got %v, want ErrNotDirectory", err)
	}
	if _, err := fs.Read(ctx, "Docs"); !errors.Is(err, ErrNotFile) {
		t.Errorf("Read on dir: got %v, want ErrNotFile", err)
	}
}

func TestPagination(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 250; i++ {
		name := filepath.Join(root, fmt.Sprintf("f%03d", i))
		if err := os.WriteFile(name, []byte("x"), 0o644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}

	fs, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := context.Background()

	listing, err := fs.List(ctx, "/", models.ListOptions{PageSize: 100})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if !listing.HasMore {
		t.Fatal("expected HasMore on first page")
	}
	if len(listing.Items) != 100 {
		t.Fatalf("first page has %d items, want 100", len(listing.Items))
	}

	page2, err := fs.List(ctx, "/", models.ListOptions{PageSize: 100, Cursor: listing.NextCursor})
	if err != nil {
		t.Fatalf("List page2: %v", err)
	}
	if !page2.HasMore || len(page2.Items) != 100 {
		t.Fatalf("page2: hasMore=%v items=%d", page2.HasMore, len(page2.Items))
	}

	page3, err := fs.List(ctx, "/", models.ListOptions{PageSize: 100, Cursor: page2.NextCursor})
	if err != nil {
		t.Fatalf("List page3: %v", err)
	}
	if page3.HasMore || len(page3.Items) != 50 {
		t.Fatalf("page3: hasMore=%v items=%d, want 50", page3.HasMore, len(page3.Items))
	}
}
