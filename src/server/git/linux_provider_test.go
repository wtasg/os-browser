package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func requireGit(t *testing.T) string {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not available in environment")
	}
	return git
}

func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func initRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	run(t, dir, "init", "-q", "-b", "main")
	run(t, dir, "config", "user.email", "test@example.com")
	run(t, dir, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(dir, "file.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, dir, "add", "-A")
	run(t, dir, "commit", "-q", "-m", "init")
	return dir
}

func TestRepositoryInfoNonRepo(t *testing.T) {
	requireGit(t)
	p := New()
	info, err := p.RepositoryInfo(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("RepositoryInfo: %v", err)
	}
	if info.IsGitRepository {
		t.Error("IsGitRepository = true for plain directory")
	}
}

func TestRepositoryInfoClean(t *testing.T) {
	requireGit(t)
	dir := initRepo(t)
	p := New()
	info, err := p.RepositoryInfo(context.Background(), dir)
	if err != nil {
		t.Fatalf("RepositoryInfo: %v", err)
	}
	if !info.IsGitRepository {
		t.Fatal("IsGitRepository = false for git repo")
	}
	if info.RepositoryRoot != dir {
		t.Errorf("RepositoryRoot = %q, want %q", info.RepositoryRoot, dir)
	}
	if info.Branch != "main" {
		t.Errorf("Branch = %q, want main", info.Branch)
	}
	if !info.WorkingTreeClean {
		t.Error("WorkingTreeClean = false for committed tree")
	}
}

func TestRepositoryInfoDirty(t *testing.T) {
	requireGit(t)
	dir := initRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "file.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	p := New()
	info, err := p.RepositoryInfo(context.Background(), dir)
	if err != nil {
		t.Fatalf("RepositoryInfo: %v", err)
	}
	if info.WorkingTreeClean {
		t.Error("WorkingTreeClean = true with modified + untracked files")
	}
}

func TestRepositoryInfoSubdirectory(t *testing.T) {
	requireGit(t)
	dir := initRepo(t)
	sub := filepath.Join(dir, "sub", "nested")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	p := New()
	info, err := p.RepositoryInfo(context.Background(), sub)
	if err != nil {
		t.Fatalf("RepositoryInfo: %v", err)
	}
	if !info.IsGitRepository {
		t.Fatal("IsGitRepository = false for nested dir inside repo")
	}
	if info.RepositoryRoot != dir {
		t.Errorf("RepositoryRoot = %q, want %q", info.RepositoryRoot, dir)
	}
}

func TestRepositoryInfoDetachedHead(t *testing.T) {
	requireGit(t)
	dir := initRepo(t)
	run(t, dir, "checkout", "-q", "--detach")

	p := New()
	info, err := p.RepositoryInfo(context.Background(), dir)
	if err != nil {
		t.Fatalf("RepositoryInfo: %v", err)
	}
	if info.Branch != detachedBranchLabel {
		t.Errorf("Branch = %q, want %q", info.Branch, detachedBranchLabel)
	}
}

func TestRepositoryInfoFilePathInsideRepo(t *testing.T) {
	requireGit(t)
	dir := initRepo(t)
	file := filepath.Join(dir, "file.txt")

	p := New()
	info, err := p.RepositoryInfo(context.Background(), file)
	if err != nil {
		t.Fatalf("RepositoryInfo: %v", err)
	}
	if !info.IsGitRepository {
		t.Fatal("IsGitRepository = false for file inside repo")
	}
}

func TestRepositoryInfoWorktree(t *testing.T) {
	requireGit(t)
	dir := initRepo(t)
	wt := filepath.Join(t.TempDir(), "worktree")
	run(t, dir, "worktree", "add", "-q", "--detach", wt)

	p := New()
	info, err := p.RepositoryInfo(context.Background(), wt)
	if err != nil {
		t.Fatalf("RepositoryInfo: %v", err)
	}
	if !info.IsGitRepository {
		t.Fatal("IsGitRepository = false for linked worktree")
	}
	if info.RepositoryRoot != wt {
		t.Errorf("RepositoryRoot = %q, want %q", info.RepositoryRoot, wt)
	}
	if info.Branch != detachedBranchLabel {
		t.Errorf("Branch = %q, want %q (detached worktree)", info.Branch, detachedBranchLabel)
	}
}

func TestNearestRootCaching(t *testing.T) {
	requireGit(t)
	repo := initRepo(t)
	outside := t.TempDir()

	p := New()
	if got := p.nearestRoot(outside); got != "" {
		t.Fatalf("nearestRoot(outside) = %q, want empty", got)
	}
	if got := p.nearestRoot(filepath.Join(outside, "a", "b")); got != "" {
		t.Fatalf("nearestRoot(nested outside) = %q, want empty (cached no-repo)", got)
	}
	if got := p.nearestRoot(repo); got != repo {
		t.Fatalf("nearestRoot(repo) = %q, want %q", got, repo)
	}
	if got := p.nearestRoot(filepath.Join(repo, "sub")); got != repo {
		t.Fatalf("nearestRoot(sub) = %q, want %q (cached root)", got, repo)
	}
}

func TestGitSafeEnv(t *testing.T) {
	t.Setenv("GIT_DIR", "/evil")
	t.Setenv("PATH", "/usr/bin")
	t.Setenv("GIT_TERMINAL_PROMPT", "1")

	env := gitSafeEnv()
	joined := strings.Join(env, "\n")
	if strings.Contains(joined, "GIT_DIR=") {
		t.Error("GIT_DIR not stripped from subprocess env")
	}
	if !strings.Contains(joined, "GIT_TERMINAL_PROMPT=0") {
		t.Error("GIT_TERMINAL_PROMPT=0 not forced")
	}
	if !strings.Contains(joined, "GIT_OPTIONAL_LOCKS=0") {
		t.Error("GIT_OPTIONAL_LOCKS=0 not set")
	}
}

func TestRepositoryInfoGitUnavailable(t *testing.T) {
	dir := t.TempDir()
	p := &LinuxProvider{
		gitBin:        filepath.Join(dir, "definitely-not-git"),
		statusTimeout: defaultStatusTimeout,
		roots:         make(map[string]string),
	}
	info, err := p.RepositoryInfo(context.Background(), dir)
	if err != nil {
		t.Fatalf("RepositoryInfo: %v (must not error when git is unavailable)", err)
	}
	if info != nil {
		t.Errorf("expected nil info when git is unavailable, got %+v", info)
	}
}

func TestRepositoryInfoCancelledContext(t *testing.T) {
	requireGit(t)
	dir := initRepo(t)
	p := New()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := p.RepositoryInfo(ctx, dir); err == nil {
		t.Fatal("RepositoryInfo with cancelled context: expected error")
	}
}
