package database

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/url"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/wtasg/os-browser/src/server/config"
)

func repoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}

func testStore(t *testing.T) *PostgresStore {
	t.Helper()
	cfg, err := config.LoadFromFile(filepath.Join(repoRoot(), ".env"))
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	store, err := Connect(ctx, cfg.Database,
		WithConnectTimeout(2*time.Second),
		WithRetryAttempts(1),
		WithMigrations(false),
	)
	if err != nil {
		t.Skipf("postgres unreachable, skipping integration test: %v", err)
	}
	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := store.pool.Exec(ctx, `TRUNCATE TABLE recent_files, user_settings, favorites`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	t.Cleanup(store.Close)
	return store
}

func TestConnectUnreachable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	_, err := Connect(ctx, config.Database{
		Host:     "127.0.0.1",
		Port:     1,
		Name:     "os_browser",
		User:     "osbrowser1user",
		Password: "",
	}, WithConnectTimeout(time.Second), WithRetryAttempts(1))
	if err == nil {
		t.Fatal("expected error for unreachable database")
	}
	if !strings.Contains(err.Error(), "connect to postgres") {
		t.Errorf("error should be a clean connection error, got: %v", err)
	}
}

func TestMigrationsEmbedded(t *testing.T) {
	names, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	if len(names) == 0 {
		t.Fatal("no migrations embedded")
	}
	first := names[0]
	data, err := migrationsFS.ReadFile(first)
	if err != nil {
		t.Fatal(err)
	}
	sql := string(data)
	for _, want := range []string{"recent_files", "user_settings", "path_unique"} {
		if !strings.Contains(sql, want) {
			t.Errorf("migration %s missing %q", first, want)
		}
	}
}

func TestDatabaseURL(t *testing.T) {
	got := databaseURL(config.Database{
		Host:     "localhost",
		Port:     5432,
		Name:     "os_browser",
		User:     "osbrowser1user",
		Password: "p@ss:/word",
	})
	u, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	pass, _ := u.User.Password()
	if pass != "p@ss:/word" {
		t.Errorf("password round-trip = %q", pass)
	}
	if u.Host != "localhost:5432" {
		t.Errorf("host = %q", u.Host)
	}
	if u.Path != "/os_browser" {
		t.Errorf("path = %q", u.Path)
	}
}

func TestMigrateIdempotent(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	var count int
	if err := store.pool.QueryRow(ctx,
		`SELECT count(*) FROM schema_migrations`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	names, _ := fs.Glob(migrationsFS, "migrations/*.sql")
	if count != len(names) {
		t.Errorf("schema_migrations rows = %d, want %d", count, len(names))
	}
}

func TestRecentUpsertNoDuplicates(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()

	if err := store.AddRecent(ctx, "/home/user/a.txt", "file"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	if err := store.AddRecent(ctx, "/home/user/a.txt", "file"); err != nil {
		t.Fatal(err)
	}

	recent, err := store.ListRecent(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(recent) != 1 {
		t.Fatalf("got %d recent entries, want 1 (no duplicate rows)", len(recent))
	}
	if recent[0].Path != "/home/user/a.txt" {
		t.Errorf("path = %q", recent[0].Path)
	}
	if recent[0].FileType != "file" {
		t.Errorf("file_type = %q", recent[0].FileType)
	}
	if recent[0].OpenedAt.IsZero() {
		t.Error("opened_at not set")
	}
}

func TestRecentOrderAndPrune(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		path := "/home/user/f" + string(rune('0'+i)) + ".txt"
		if err := store.AddRecent(ctx, path, "file"); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Millisecond)
	}

	recent, err := store.ListRecent(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(recent) != 5 {
		t.Fatalf("got %d entries, want 5", len(recent))
	}
	if recent[0].Path != "/home/user/f4.txt" {
		t.Errorf("newest first: got %q, want /home/user/f4.txt", recent[0].Path)
	}

	if err := store.PruneRecent(ctx, 2); err != nil {
		t.Fatal(err)
	}
	recent, err = store.ListRecent(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(recent) != 2 {
		t.Fatalf("after prune: got %d entries, want 2", len(recent))
	}
	if recent[0].Path != "/home/user/f4.txt" || recent[1].Path != "/home/user/f3.txt" {
		t.Errorf("prune kept wrong entries: %+v", recent)
	}
}

func TestRecentLimit(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		if err := store.AddRecent(ctx, "/home/user/l"+string(rune('0'+i))+".txt", "file"); err != nil {
			t.Fatal(err)
		}
	}
	recent, err := store.ListRecent(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(recent) != 3 {
		t.Fatalf("ListRecent(3) = %d entries, want 3", len(recent))
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()

	want := map[string]any{"theme": "dark", "density": 1.5}
	if err := store.SetSetting(ctx, "ui", want); err != nil {
		t.Fatal(err)
	}

	raw, found, err := store.GetSetting(ctx, "ui")
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatal("setting not found")
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode setting: %v", err)
	}
	if got["theme"] != "dark" || got["density"] != 1.5 {
		t.Errorf("round-trip = %v", got)
	}

	if _, found, err := store.GetSetting(ctx, "missing"); err != nil || found {
		t.Errorf("missing setting: found=%v err=%v", found, err)
	}
}

func TestSettingsOverwrite(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()

	if err := store.SetSetting(ctx, "ui", map[string]any{"theme": "light"}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetSetting(ctx, "ui", map[string]any{"theme": "dark"}); err != nil {
		t.Fatal(err)
	}
	raw, found, err := store.GetSetting(ctx, "ui")
	if err != nil || !found {
		t.Fatalf("get: found=%v err=%v", found, err)
	}
	if !strings.Contains(string(raw), `"dark"`) {
		t.Errorf("expected overwritten value, got %s", raw)
	}
}

func TestListSettings(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()

	if err := store.SetSetting(ctx, "ui", map[string]any{"theme": "dark"}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetSetting(ctx, "view", "list"); err != nil {
		t.Fatal(err)
	}

	all, err := store.ListSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("settings = %d, want 2", len(all))
	}
	if !strings.Contains(string(all["ui"]), `"dark"`) {
		t.Errorf("ui = %s", all["ui"])
	}
	if !strings.Contains(string(all["view"]), `"list"`) {
		t.Errorf("view = %s", all["view"])
	}
}

// TestFavoriteAddUpsertNoDuplicates verifies re-favoriting a path keeps a
// single row (ON CONFLICT) and refreshes it (plan.md §15).
func TestFavoriteAddUpsertNoDuplicates(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()

	first, err := store.AddFavorite(ctx, "~/report.pdf", "report.pdf", "file")
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == 0 || first.Path != "~/report.pdf" || first.Name != "report.pdf" {
		t.Errorf("first = %+v", first)
	}
	time.Sleep(5 * time.Millisecond)
	second, err := store.AddFavorite(ctx, "~/report.pdf", "report.pdf", "file")
	if err != nil {
		t.Fatal(err)
	}

	favorites, err := store.ListFavorites(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(favorites) != 1 {
		t.Fatalf("got %d favorites, want 1 (no duplicate rows)", len(favorites))
	}
	if favorites[0].ID != first.ID {
		t.Errorf("id changed across upsert: %d → %d", first.ID, favorites[0].ID)
	}
	if second.ID != first.ID {
		t.Errorf("second id = %d, want %d", second.ID, first.ID)
	}
	if favorites[0].FavoritedAt.Before(first.FavoritedAt) {
		t.Error("favorited_at not refreshed on upsert")
	}
}

func TestFavoriteOrderingAndRemove(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()

	_, err := store.AddFavorite(ctx, "~/a.txt", "a.txt", "file")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	b, err := store.AddFavorite(ctx, "~/b.txt", "b.txt", "file")
	if err != nil {
		t.Fatal(err)
	}

	favorites, err := store.ListFavorites(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(favorites) != 2 || favorites[0].Path != "~/b.txt" || favorites[1].Path != "~/a.txt" {
		t.Fatalf("newest first = %+v", favorites)
	}

	isFav, err := store.IsFavorite(ctx, "~/a.txt")
	if err != nil || !isFav {
		t.Fatalf("isFavorite(a) = %v err=%v", isFav, err)
	}

	if err := store.RemoveFavorite(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	favorites, err = store.ListFavorites(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(favorites) != 1 || favorites[0].Path != "~/a.txt" {
		t.Fatalf("after remove = %+v", favorites)
	}

	// Removing a nonexistent id is a no-op, not an error.
	if err := store.RemoveFavorite(ctx, b.ID); err != nil {
		t.Errorf("remove nonexistent: %v", err)
	}
}
