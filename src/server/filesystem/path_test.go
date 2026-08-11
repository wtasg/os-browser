package filesystem

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/wtasg/os-browser/src/server/models"
)

func TestRejectTraversal(t *testing.T) {
	fs := newTestFS(t)

	cases := []string{
		"..",
		"../",
		"../..",
		"../../",
		"../../../etc",
		"../../../etc/passwd",
		"/etc/passwd",
		"/home",
		"/tmp",
		"a/../b",
		"a/../../b",
		"a/..",
		"Documents/..",
		"Documents/../..",
		"Documents/../../etc",
		"./a",
		"./",
		"a/.",
		"a/./b",
		"a//b",
		"a///b",
		"Documents//report.pdf",
		"Documents//",
	}
	for _, p := range cases {
		t.Run("reject_"+p, func(t *testing.T) {
			if _, err := fs.resolve(p); !errors.Is(err, ErrInvalidPath) {
				t.Errorf("resolve(%q) = %v, want ErrInvalidPath", p, err)
			}
		})
	}
}

func TestEncodedTraversalRejected(t *testing.T) {
	fs := newTestFS(t)

	cases := []string{
		"..%2f",
		"%2e%2e%2f",
		"%2e%2e/",
		"..%2f..%2fetc",
		"%2e%2e%2f%2e%2e%2fetc",
		"%2e%2e%2f%2e%2e%2fetc%2fpasswd",
		"Documents%2f%2e%2e%2f..%2fetc",
		"%2fetc%2fpasswd",
		"%2fhome%2fuser",
		"..%2f..%2f..%2fetc%2fpasswd",
	}
	for _, enc := range cases {
		decoded, err := url.PathUnescape(enc)
		if err != nil {
			t.Fatalf("PathUnescape(%q): %v", enc, err)
		}
		t.Run("reject_"+enc, func(t *testing.T) {
			if _, err := fs.resolve(decoded); !errors.Is(err, ErrInvalidPath) {
				t.Errorf("resolve(%q -> %q) = %v, want ErrInvalidPath", enc, decoded, err)
			}
		})
	}
}

func TestEncodedVariantsCannotEscape(t *testing.T) {
	fs := newTestFS(t)

	// These decode to literal single-component filenames (not separators on
	// Linux), so they must never traverse — but the target file does not
	// exist, so resolve must return a clean error rather than a path.
	cases := []string{
		"%252e%252e%252f", // decodes once to "%2e%2e%2f" (literal name)
		"%252fetc%252fpasswd",
		"..%5c..%5cetc", // backslash is a literal filename char on Linux
		"..%5c",
		"%2e%2e%5c%2e%2e%5cetc",
	}
	for _, enc := range cases {
		decoded, err := url.PathUnescape(enc)
		if err != nil {
			t.Fatalf("PathUnescape(%q): %v", enc, err)
		}
		t.Run("safe_"+enc, func(t *testing.T) {
			if _, err := fs.resolve(decoded); err == nil {
				t.Errorf("resolve(%q -> %q): expected error, got path", enc, decoded)
			}
		})
	}
}

func TestValidPathsResolve(t *testing.T) {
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
		t.Run("resolve_"+tc.logical, func(t *testing.T) {
			got, err := fs.resolve(tc.logical)
			if err != nil {
				t.Fatalf("resolve(%q): %v", tc.logical, err)
			}
			if got != tc.want {
				t.Errorf("resolve(%q) = %q, want %q", tc.logical, got, tc.want)
			}
		})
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
	ctx := context.Background()

	if _, err := fs.resolve("escape"); !errors.Is(err, ErrOutsideRoot) {
		t.Errorf("resolve(escape) = %v, want ErrOutsideRoot", err)
	}
	if _, err := fs.resolve("escape/secret.txt"); !errors.Is(err, ErrOutsideRoot) {
		t.Errorf("resolve(escape/secret.txt) = %v, want ErrOutsideRoot", err)
	}
	if _, err := fs.Stat(ctx, "escape"); err == nil {
		t.Error("Stat through escaping symlink: expected error")
	}
	if _, err := fs.Read(ctx, "escape/secret.txt"); err == nil {
		t.Error("Read through escaping symlink: expected error")
	}
	if _, err := fs.List(ctx, "escape", models.ListOptions{}); err == nil {
		t.Error("List through escaping symlink: expected error")
	}
}

func TestSymlinkChainEscapeBlocked(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "link2")); err != nil {
		t.Fatalf("Symlink link2: %v", err)
	}
	if err := os.Symlink("link2", filepath.Join(root, "link1")); err != nil {
		t.Fatalf("Symlink link1: %v", err)
	}

	fs, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if _, err := fs.resolve("link1"); !errors.Is(err, ErrOutsideRoot) {
		t.Errorf("resolve(link1 chain) = %v, want ErrOutsideRoot", err)
	}
}

func TestRelativeSymlinkEscapeBlocked(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "root")
	outside := filepath.Join(parent, "outside")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatalf("MkdirAll outside: %v", err)
	}
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("MkdirAll root: %v", err)
	}
	if err := os.Symlink("../outside", filepath.Join(root, "rel")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	fs, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if _, err := fs.resolve("rel"); !errors.Is(err, ErrOutsideRoot) {
		t.Errorf("resolve(rel) = %v, want ErrOutsideRoot", err)
	}
	if _, err := fs.resolve("rel/secret.txt"); !errors.Is(err, ErrOutsideRoot) {
		t.Errorf("resolve(rel/secret.txt) = %v, want ErrOutsideRoot", err)
	}
}

func TestDanglingSymlinkHandledSafely(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink(filepath.Join(root, "does-not-exist"), filepath.Join(root, "dangling")); err != nil {
		t.Fatalf("Symlink: %v", err)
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
	if len(listing.Items) != 1 {
		t.Fatalf("List items = %d, want 1", len(listing.Items))
	}
	if listing.Items[0].Type != models.EntryTypeSymlink {
		t.Errorf("dangling entry type = %q, want symlink", listing.Items[0].Type)
	}
	if listing.Items[0].SymlinkTarget == "" {
		t.Error("dangling symlink target not reported")
	}

	if _, err := fs.Stat(ctx, "dangling"); err == nil {
		t.Error("Stat on dangling symlink: expected error")
	}
	if _, err := fs.Read(ctx, "dangling"); err == nil {
		t.Error("Read on dangling symlink: expected error")
	}
}

func TestSymlinkWithinRootAllowed(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "real"), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "real", "f.txt"), []byte("data"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "alias")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	fs, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := context.Background()

	if _, err := fs.List(ctx, "alias", models.ListOptions{}); err != nil {
		t.Errorf("List through in-root symlink: %v", err)
	}
	info, err := fs.Stat(ctx, "alias/f.txt")
	if err != nil {
		t.Fatalf("Stat through in-root symlink: %v", err)
	}
	if info.Name != "f.txt" || info.Size != 4 {
		t.Errorf("Stat = %+v", info)
	}
}

func TestMissingFilesGiveCleanErrors(t *testing.T) {
	fs := newTestFS(t)
	ctx := context.Background()

	missing := []string{"nope", "nope.txt", "a/b/c", "Documents/missing"}
	for _, p := range missing {
		t.Run(p, func(t *testing.T) {
			if _, err := fs.Stat(ctx, p); err == nil {
				t.Error("Stat: expected error")
			}
			if _, err := fs.Read(ctx, p); err == nil {
				t.Error("Read: expected error")
			}
			if _, err := fs.List(ctx, p, models.ListOptions{}); err == nil {
				t.Error("List: expected error")
			}
		})
	}
}

func TestGarbageInputsNeverPanic(t *testing.T) {
	fs := newTestFS(t)

	garbage := []string{
		"",
		".",
		"..",
		" ",
		"\t",
		"a b/c d",
		"\x00",
		"a\x00b",
		"\xff\xfe",
		"...",
		"~",
		"*",
		"a/b/c/d/e/f/g/h",
		"/",
		"Documents\\..\\..",
		"a?b#c",
		"1000-character-max:" + repeatStr("x", 1000),
	}
	for _, g := range garbage {
		g := g
		t.Run("input", func(t *testing.T) {
			_, _ = fs.resolve(g)
		})
	}
}

func repeatStr(s string, n int) string {
	out := make([]byte, 0, len(s)*n)
	for i := 0; i < n; i++ {
		out = append(out, s...)
	}
	return string(out)
}

// TestAppToLogical covers the application-path conversion used by favorites
// (plan.md §3, §14): "~/..." form, root "~", absolute paths inside/outside the
// root, and already-logical paths.
func TestAppToLogical(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "Documents"), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	fs, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	cases := []struct {
		app  string
		want string
	}{
		{app: "~", want: ""},
		{app: "~/", want: ""},
		{app: "~/README.md", want: "README.md"},
		{app: "~/Documents", want: "Documents"},
		{app: filepath.Join(root, "README.md"), want: "README.md"},
		{app: filepath.Join(root, "Documents"), want: "Documents"},
		{app: "README.md", want: "README.md"},
		{app: "  ~/README.md  ", want: "README.md"},
		{app: "~/a/b/c", want: "a/b/c"},
	}
	for _, tc := range cases {
		t.Run("convert_"+tc.app, func(t *testing.T) {
			got, err := fs.AppToLogical(tc.app)
			if err != nil {
				t.Fatalf("AppToLogical(%q): %v", tc.app, err)
			}
			if got != tc.want {
				t.Errorf("AppToLogical(%q) = %q, want %q", tc.app, got, tc.want)
			}
		})
	}

	rejected := []string{
		"",
		" ",
		"/",
		filepath.Join(t.TempDir(), "outside"), // absolute path outside the root
		"/etc/passwd",
	}
	for _, p := range rejected {
		t.Run("reject_"+p, func(t *testing.T) {
			if _, err := fs.AppToLogical(p); err == nil {
				t.Errorf("AppToLogical(%q): expected error", p)
			}
		})
	}
}

// TestLogicalToApp covers the storage/wire form produced for favorites.
func TestLogicalToApp(t *testing.T) {
	fs, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	cases := []struct {
		logical string
		want    string
	}{
		{logical: "", want: "~"},
		{logical: "/", want: "~"},
		{logical: "README.md", want: "~/README.md"},
		{logical: "/README.md", want: "~/README.md"},
		{logical: "projects/os-browser", want: "~/projects/os-browser"},
	}
	for _, tc := range cases {
		if got := fs.LogicalToApp(tc.logical); got != tc.want {
			t.Errorf("LogicalToApp(%q) = %q, want %q", tc.logical, got, tc.want)
		}
	}
}
