package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wtasg/os-browser/src/server/database"
	"github.com/wtasg/os-browser/src/server/disk"
	"github.com/wtasg/os-browser/src/server/models"
	"github.com/wtasg/os-browser/src/server/network"
)

type fakeDisks struct {
	disks []disk.Disk
	err   error
}

func (f *fakeDisks) ListDisks(_ context.Context) ([]disk.Disk, error) { return f.disks, f.err }

type fakeNetwork struct {
	ifaces []network.NetworkInterface
	conns  []network.NetworkConnection
	bt     []network.BluetoothDevice
	usb    []network.USBDevice
	err    error
}

func (f *fakeNetwork) Interfaces(_ context.Context) ([]network.NetworkInterface, error) {
	return f.ifaces, f.err
}

func (f *fakeNetwork) Connections(_ context.Context) ([]network.NetworkConnection, error) {
	return f.conns, f.err
}

func (f *fakeNetwork) Bluetooth(_ context.Context) ([]network.BluetoothDevice, error) {
	return f.bt, f.err
}

func (f *fakeNetwork) USB(_ context.Context) ([]network.USBDevice, error) {
	return f.usb, f.err
}

type fakeGit struct {
	info *models.GitInfo
	err  error
	got  string
}

func (f *fakeGit) RepositoryInfo(_ context.Context, path string) (*models.GitInfo, error) {
	f.got = path
	return f.info, f.err
}

type fakeStore struct {
	database.Store
	recentFiles []database.RecentFile
	favorites   []database.Favorite
	settings    map[string]json.RawMessage
	addCalls    []string
	err         error
}

func (f *fakeStore) ListRecent(_ context.Context, limit int) ([]database.RecentFile, error) {
	if f.err != nil {
		return nil, f.err
	}
	if limit > 0 && limit < len(f.recentFiles) {
		return f.recentFiles[:limit], nil
	}
	return f.recentFiles, nil
}

func (f *fakeStore) AddRecent(_ context.Context, path, fileType string) error {
	if f.err != nil {
		return f.err
	}
	f.addCalls = append(f.addCalls, path)
	f.recentFiles = append([]database.RecentFile{
		{Path: path, FileType: fileType, OpenedAt: time.Now()},
	}, f.recentFiles...)
	return nil
}

func (f *fakeStore) ListSettings(_ context.Context) (map[string]json.RawMessage, error) {
	return f.settings, f.err
}

func (f *fakeStore) SetSetting(_ context.Context, key string, value any) error {
	if f.err != nil {
		return f.err
	}
	encoded, _ := json.Marshal(value)
	f.settings[key] = encoded
	return nil
}

func (f *fakeStore) AddFavorite(_ context.Context, path, name, fileType string) (*database.Favorite, error) {
	if f.err != nil {
		return nil, f.err
	}
	fav := &database.Favorite{Path: path, Name: name, FileType: fileType, FavoritedAt: time.Now()}
	replaced := false
	for i, existing := range f.favorites {
		if existing.Path == path {
			fav.ID = existing.ID
			f.favorites[i] = *fav
			replaced = true
			break
		}
	}
	if !replaced {
		fav.ID = int64(len(f.favorites) + 1)
		f.favorites = append([]database.Favorite{*fav}, f.favorites...)
	}
	return fav, nil
}

func (f *fakeStore) RemoveFavorite(_ context.Context, id int64) error {
	if f.err != nil {
		return f.err
	}
	kept := f.favorites[:0]
	for _, fav := range f.favorites {
		if fav.ID != id {
			kept = append(kept, fav)
		}
	}
	f.favorites = kept
	return nil
}

func (f *fakeStore) ListFavorites(_ context.Context) ([]database.Favorite, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.favorites, nil
}

func (f *fakeStore) IsFavorite(_ context.Context, path string) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	for _, fav := range f.favorites {
		if fav.Path == path {
			return true, nil
		}
	}
	return false, nil
}

func do(t *testing.T, method, url, path, body string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url+path, bytes.NewReader([]byte(body)))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	var out []byte
	if resp.ContentLength != 0 {
		out = make([]byte, 0)
		buf := new(bytes.Buffer)
		if _, err := buf.ReadFrom(resp.Body); err != nil {
			t.Fatal(err)
		}
		out = buf.Bytes()
	}
	return resp, out
}

func TestDisksWithInRoot(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "data")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	fd := &fakeDisks{disks: []disk.Disk{
		{Device: "/dev/sda1", MountPoint: root, Filesystem: "ext4"},
		{Device: "/dev/sdb1", MountPoint: nested, Filesystem: "ext4"},
		{Device: "/dev/sdc1", MountPoint: "/mnt/usb", Filesystem: "vfat"},
	}}
	ts := newTestServer(t, root, WithDisks(fd))

	resp, body := do(t, http.MethodGet, ts.URL, "/api/disks", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	var entries []diskEntry
	if err := json.Unmarshal(body, &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("entries = %d, want 3", len(entries))
	}
	if entries[0].Path != "/" {
		t.Errorf("root mount path = %q, want /: %+v", entries[0].Path, entries[0])
	}
	if entries[1].Path != "/data" {
		t.Errorf("nested mount path = %q, want /data: %+v", entries[1].Path, entries[1])
	}
	if entries[2].Path != "" {
		t.Errorf("mount outside root must not be navigable, got path %q: %+v", entries[2].Path, entries[2])
	}
}

func TestDisksProviderNil(t *testing.T) {
	ts := newTestServer(t, t.TempDir())
	resp, body := do(t, http.MethodGet, ts.URL, "/api/disks", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if strings.TrimSpace(string(body)) != "[]" {
		t.Errorf("body = %s, want []", body)
	}
}

func TestNetworkEndpoints(t *testing.T) {
	fn := &fakeNetwork{
		ifaces: []network.NetworkInterface{{Name: "eth0", Up: true, Type: "ethernet"}},
		conns:  []network.NetworkConnection{{Type: "ethernet", Address: "192.168.1.5", Status: "established"}},
		bt:     []network.BluetoothDevice{{Name: "Speaker", Address: "AA:BB:CC:DD:EE:FF"}},
		usb:    []network.USBDevice{{Bus: "1", Device: "2", Name: "Keyboard"}},
	}
	ts := newTestServer(t, t.TempDir(), WithNetwork(fn))

	cases := []struct {
		path string
		want string
	}{
		{"/api/network/interfaces", `"name":"eth0"`},
		{"/api/network/connections", `"address":"192.168.1.5"`},
		{"/api/network/bluetooth", `"AA:BB:CC:DD:EE:FF"`},
		{"/api/network/usb", `"name":"Keyboard"`},
	}
	for _, tc := range cases {
		resp, body := do(t, http.MethodGet, ts.URL, tc.path, "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s status = %d", tc.path, resp.StatusCode)
		}
		if !strings.Contains(string(body), tc.want) {
			t.Errorf("%s missing %s: %s", tc.path, tc.want, body)
		}
	}
}

func TestNetworkProviderNilEmpty(t *testing.T) {
	ts := newTestServer(t, t.TempDir())
	for _, p := range []string{"/api/network/interfaces", "/api/network/connections", "/api/network/bluetooth", "/api/network/usb"} {
		resp, body := do(t, http.MethodGet, ts.URL, p, "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s status = %d", p, resp.StatusCode)
		}
		if strings.TrimSpace(string(body)) != "[]" {
			t.Errorf("%s body = %s, want []", p, body)
		}
	}
}

// TestNetworkNilSlicesMarshalEmpty asserts a provider that returns nil slices
// still yields `[]` on the wire — the Linux provider does this for Bluetooth
// (and USB) when no adapters/devices exist, and the client models every
// collection as an array (plan.md §16).
func TestNetworkNilSlicesMarshalEmpty(t *testing.T) {
	fn := &fakeNetwork{} // all fields nil
	ts := newTestServer(t, t.TempDir(), WithNetwork(fn))

	for _, p := range []string{"/api/network/interfaces", "/api/network/connections", "/api/network/bluetooth", "/api/network/usb"} {
		resp, body := do(t, http.MethodGet, ts.URL, p, "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s status = %d", p, resp.StatusCode)
		}
		if strings.TrimSpace(string(body)) != "[]" {
			t.Errorf("%s body = %s, want []", p, body)
		}
	}
}

func TestGitInfo(t *testing.T) {
	root := t.TempDir()
	proj := filepath.Join(root, "proj")
	if err := os.Mkdir(proj, 0o755); err != nil {
		t.Fatal(err)
	}
	fg := &fakeGit{info: &models.GitInfo{IsGitRepository: true, RepositoryRoot: proj, Branch: "main"}}
	ts := newTestServer(t, root, WithGit(fg))

	resp, body := do(t, http.MethodGet, ts.URL, "/api/git/info?path=proj", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	var info models.GitInfo
	if err := json.Unmarshal(body, &info); err != nil {
		t.Fatal(err)
	}
	if !info.IsGitRepository || info.Branch != "main" {
		t.Errorf("info = %+v", info)
	}
	if fg.got != proj {
		t.Errorf("git provider received %q, want %q", fg.got, proj)
	}
}

func TestGitInfoTraversalRejected(t *testing.T) {
	fg := &fakeGit{info: &models.GitInfo{}}
	ts := newTestServer(t, t.TempDir(), WithGit(fg))

	resp, body := do(t, http.MethodGet, ts.URL, "/api/git/info?path=..", "")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
	e := decodeError(t, body)
	if e.Error.Code != "invalid_path" {
		t.Errorf("code = %q, want invalid_path", e.Error.Code)
	}
	if fg.got != "" {
		t.Errorf("git provider should not be called on traversal, got %q", fg.got)
	}
}

func TestGitInfoMissingPath(t *testing.T) {
	fg := &fakeGit{info: &models.GitInfo{}}
	ts := newTestServer(t, t.TempDir(), WithGit(fg))

	resp, _ := do(t, http.MethodGet, ts.URL, "/api/git/info?path=missing", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
	if fg.got != "" {
		t.Errorf("git provider should not be called for missing path")
	}
}

func TestGitInfoNilReturnsNull(t *testing.T) {
	fg := &fakeGit{}
	ts := newTestServer(t, t.TempDir(), WithGit(fg))

	resp, body := do(t, http.MethodGet, ts.URL, "/api/git/info", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if strings.TrimSpace(string(body)) != "null" {
		t.Errorf("body = %s, want null", body)
	}
}

func TestRecentList(t *testing.T) {
	fs := &fakeStore{recentFiles: []database.RecentFile{
		{Path: "a.txt", FileType: "text", OpenedAt: time.Now()},
	}}
	ts := newTestServer(t, t.TempDir(), WithDatabase(fs))

	resp, body := do(t, http.MethodGet, ts.URL, "/api/recent", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	if !strings.Contains(string(body), `"path":"a.txt"`) {
		t.Errorf("body missing entry: %s", body)
	}
}

func TestRecentListBadLimit(t *testing.T) {
	fs := &fakeStore{}
	ts := newTestServer(t, t.TempDir(), WithDatabase(fs))

	resp, _ := do(t, http.MethodGet, ts.URL, "/api/recent?limit=abc", "")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

// TestRecentListOrderedBounded asserts the API returns the store's newest-first
// order, capped at the requested limit (plan.md §13).
func TestRecentListOrderedBounded(t *testing.T) {
	base := time.Now()
	fs := &fakeStore{recentFiles: []database.RecentFile{
		{Path: "c.txt", FileType: "text", OpenedAt: base.Add(2 * time.Minute)},
		{Path: "b.txt", FileType: "text", OpenedAt: base.Add(time.Minute)},
		{Path: "a.txt", FileType: "text", OpenedAt: base},
	}}
	ts := newTestServer(t, t.TempDir(), WithDatabase(fs))

	resp, body := do(t, http.MethodGet, ts.URL, "/api/recent?limit=2", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	var files []database.RecentFile
	if err := json.Unmarshal(body, &files); err != nil {
		t.Fatalf("unmarshal: %v (body=%s)", err, body)
	}
	if len(files) != 2 {
		t.Fatalf("limit=2 returned %d entries, want 2", len(files))
	}
	if files[0].Path != "c.txt" || files[1].Path != "b.txt" {
		t.Errorf("order = [%s %s], want newest-first [c.txt b.txt]", files[0].Path, files[1].Path)
	}
}

func TestRecentAdd(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	fs := &fakeStore{settings: map[string]json.RawMessage{}}
	ts := newTestServer(t, root, WithDatabase(fs))

	resp, body := do(t, http.MethodPost, ts.URL, "/api/recent", `{"path":"a.txt","file_type":"text"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	if len(fs.addCalls) != 1 || fs.addCalls[0] != "a.txt" {
		t.Errorf("addCalls = %v", fs.addCalls)
	}
	if !strings.Contains(string(body), `"path":"a.txt"`) {
		t.Errorf("response missing entry: %s", body)
	}
}

func TestRecentAddTraversalRejected(t *testing.T) {
	fs := &fakeStore{settings: map[string]json.RawMessage{}}
	ts := newTestServer(t, t.TempDir(), WithDatabase(fs))

	resp, body := do(t, http.MethodPost, ts.URL, "/api/recent", `{"path":"../etc/passwd"}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
	e := decodeError(t, body)
	if e.Error.Code != "invalid_path" {
		t.Errorf("code = %q, want invalid_path", e.Error.Code)
	}
	if len(fs.addCalls) != 0 {
		t.Errorf("traversal path must not be recorded, got %v", fs.addCalls)
	}
}

func TestRecentAddMissingFileRejected(t *testing.T) {
	fs := &fakeStore{settings: map[string]json.RawMessage{}}
	ts := newTestServer(t, t.TempDir(), WithDatabase(fs))

	resp, _ := do(t, http.MethodPost, ts.URL, "/api/recent", `{"path":"nope.txt"}`)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
	if len(fs.addCalls) != 0 {
		t.Errorf("missing path must not be recorded")
	}
}

func TestRecentAddBadJSON(t *testing.T) {
	fs := &fakeStore{settings: map[string]json.RawMessage{}}
	ts := newTestServer(t, t.TempDir(), WithDatabase(fs))

	resp, _ := do(t, http.MethodPost, ts.URL, "/api/recent", `{not json`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestSettingsGetDefaults(t *testing.T) {
	fs := &fakeStore{settings: map[string]json.RawMessage{}}
	ts := newTestServer(t, t.TempDir(), WithDatabase(fs))

	resp, body := do(t, http.MethodGet, ts.URL, "/api/settings", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	var got Settings
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	want := settingsDefaults
	if got != want {
		t.Errorf("settings = %+v, want defaults %+v", got, want)
	}
}

func TestSettingsGetMergesPartialRows(t *testing.T) {
	fs := &fakeStore{settings: map[string]json.RawMessage{
		"show_hidden":  json.RawMessage(`true`),
		"default_view": json.RawMessage(`"tree"`),
		// Unknown/legacy keys must be ignored, not surfaced.
		"ui": json.RawMessage(`{"theme":"dark"}`),
	}}
	ts := newTestServer(t, t.TempDir(), WithDatabase(fs))

	resp, body := do(t, http.MethodGet, ts.URL, "/api/settings", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, body)
	}
	var got Settings
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if got.ShowHidden != true || got.DefaultView != "tree" {
		t.Errorf("persisted values not applied: %+v", got)
	}
	if got.DefaultSearchMode != "filename" || got.MaxSearchResults != 100 {
		t.Errorf("missing keys must fall back to defaults: %+v", got)
	}
}

func TestSettingsPutRoundTrip(t *testing.T) {
	fs := &fakeStore{settings: map[string]json.RawMessage{}}
	ts := newTestServer(t, t.TempDir(), WithDatabase(fs))

	body := `{"show_hidden":true,"default_view":"directory","default_search_mode":"text","max_search_results":250}`
	resp, out := do(t, http.MethodPut, ts.URL, "/api/settings", body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%s", resp.StatusCode, out)
	}
	var got Settings
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	want := Settings{ShowHidden: true, DefaultView: "directory", DefaultSearchMode: "text", MaxSearchResults: 250}
	if got != want {
		t.Errorf("PUT response = %+v, want %+v", got, want)
	}

	// Persisted rows are stored individually (key/value JSONB rows, §12).
	if len(fs.settings) != 4 {
		t.Fatalf("stored rows = %d, want 4", len(fs.settings))
	}

	resp, out = do(t, http.MethodGet, ts.URL, "/api/settings", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET status = %d", resp.StatusCode)
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("round-trip = %+v, want %+v", got, want)
	}
}

func TestSettingsPutSubsetLeavesOthersUntouched(t *testing.T) {
	fs := &fakeStore{settings: map[string]json.RawMessage{}}
	ts := newTestServer(t, t.TempDir(), WithDatabase(fs))

	do(t, http.MethodPut, ts.URL, "/api/settings", `{"default_view":"tree"}`)

	resp, out := do(t, http.MethodGet, ts.URL, "/api/settings", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var got Settings
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got.DefaultView != "tree" {
		t.Errorf("default_view = %q, want tree", got.DefaultView)
	}
	if got.ShowHidden != false || got.DefaultSearchMode != "filename" || got.MaxSearchResults != 100 {
		t.Errorf("untouched keys must keep defaults: %+v", got)
	}
	if len(fs.settings) != 1 {
		t.Errorf("stored rows = %d, want 1 (only the provided key)", len(fs.settings))
	}
}

func TestSettingsPutRejectsInvalidValues(t *testing.T) {
	fs := &fakeStore{settings: map[string]json.RawMessage{}}
	ts := newTestServer(t, t.TempDir(), WithDatabase(fs))

	cases := []struct{ body, wantErr string }{
		{`{"default_view":"cards"}`, "default_view"},
		{`{"default_search_mode":"full"}`, "default_search_mode"},
		{`{"max_search_results":75}`, "max_search_results"},
		{`{"show_hidden":"yes"}`, "show_hidden"},
	}
	for _, tc := range cases {
		resp, out := do(t, http.MethodPut, ts.URL, "/api/settings", tc.body)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("PUT %s status = %d, want 400 (body=%s)", tc.body, resp.StatusCode, out)
			continue
		}
		e := decodeError(t, out)
		if e.Error.Code != "bad_request" {
			t.Errorf("PUT %s code = %q, want bad_request", tc.body, e.Error.Code)
		}
		if !strings.Contains(e.Error.Message, tc.wantErr) {
			t.Errorf("PUT %s message = %q, want mention of %q", tc.body, e.Error.Message, tc.wantErr)
		}
	}
	if len(fs.settings) != 0 {
		t.Errorf("invalid PUTs must not persist anything, got %v", fs.settings)
	}
}

func TestSettingsPutRejectsUnknownKeys(t *testing.T) {
	fs := &fakeStore{settings: map[string]json.RawMessage{}}
	ts := newTestServer(t, t.TempDir(), WithDatabase(fs))

	resp, out := do(t, http.MethodPut, ts.URL, "/api/settings", `{"theme":"dark","default_view":"list"}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body=%s)", resp.StatusCode, out)
	}
	e := decodeError(t, out)
	if !strings.Contains(e.Error.Message, "unsupported setting key: theme") {
		t.Errorf("message = %q, want mention of unsupported key", e.Error.Message)
	}
	if len(fs.settings) != 0 {
		t.Errorf("rejected PUT must not persist anything, got %v", fs.settings)
	}
}

func TestSettingsPutBadJSON(t *testing.T) {
	fs := &fakeStore{settings: map[string]json.RawMessage{}}
	ts := newTestServer(t, t.TempDir(), WithDatabase(fs))

	resp, _ := do(t, http.MethodPut, ts.URL, "/api/settings", `not json`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestStoreUnavailable(t *testing.T) {
	ts := newTestServer(t, t.TempDir())
	resp, body := do(t, http.MethodGet, ts.URL, "/api/recent", "")
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", resp.StatusCode)
	}
	e := decodeError(t, body)
	if e.Error.Code != "unavailable" {
		t.Errorf("code = %q, want unavailable", e.Error.Code)
	}
}
