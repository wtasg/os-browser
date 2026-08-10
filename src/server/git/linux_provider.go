package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wtasg/os-browser/src/server/models"
)

const (
	defaultStatusTimeout = 5 * time.Second
	maxCacheEntries      = 8192
	detachedBranchLabel  = "(detached)"
	noRepoCacheMarker    = ""
)

type LinuxProvider struct {
	gitBin        string
	statusTimeout time.Duration
	mu            sync.Mutex
	roots         map[string]string
}

func New() *LinuxProvider {
	return &LinuxProvider{
		gitBin:        "git",
		statusTimeout: defaultStatusTimeout,
		roots:         make(map[string]string),
	}
}

// RepositoryInfo returns the nearest repository above path (walking up), the
// branch from .git/HEAD, and working-tree cleanliness via a read-only
// `git status --porcelain`.
func (p *LinuxProvider) RepositoryInfo(ctx context.Context, path string) (*models.GitInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !p.gitAvailable() {
		return nil, nil
	}
	root := p.nearestRoot(path)
	if root == "" {
		return &models.GitInfo{IsGitRepository: false}, nil
	}

	gitDir := p.resolveGitDir(root)
	branch := ""
	if gitDir != "" {
		branch = p.branchFromHead(gitDir)
	}
	clean, err := p.workingTreeClean(ctx, root)
	if err != nil {
		return nil, nil
	}
	return &models.GitInfo{
		IsGitRepository:  true,
		RepositoryRoot:   root,
		Branch:           branch,
		WorkingTreeClean: clean,
	}, nil
}

func (p *LinuxProvider) gitAvailable() bool {
	_, err := exec.LookPath(p.gitBin)
	return err == nil
}

func (p *LinuxProvider) cached(dir string) (string, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	r, ok := p.roots[dir]
	return r, ok
}

func (p *LinuxProvider) cache(dir, root string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.roots) >= maxCacheEntries {
		p.roots = make(map[string]string)
	}
	p.roots[dir] = root
}

// nearestRoot walks from start upward, consulting the cache, returning the
// nearest ancestor that contains a .git entry. An empty result means "no
// repository at or above start".
func (p *LinuxProvider) nearestRoot(start string) string {
	dir := filepath.Clean(start)
	for {
		if r, ok := p.cached(dir); ok {
			return r
		}
		if p.hasGitMarker(dir) {
			p.cache(dir, dir)
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			p.cache(dir, noRepoCacheMarker)
			return ""
		}
		dir = parent
	}
}

func (p *LinuxProvider) hasGitMarker(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil
}

// resolveGitDir handles both a .git directory and a .git file pointing at a
// gitdir (worktrees, submodules). Returns "" when unresolvable.
func (p *LinuxProvider) resolveGitDir(repoRoot string) string {
	gitPath := filepath.Join(repoRoot, ".git")
	fi, err := os.Lstat(gitPath)
	if err != nil {
		return ""
	}
	if fi.IsDir() {
		return gitPath
	}
	data, err := os.ReadFile(gitPath)
	if err != nil {
		return ""
	}
	line := strings.TrimSpace(string(data))
	if !strings.HasPrefix(line, "gitdir:") {
		return ""
	}
	g := strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
	if g == "" {
		return ""
	}
	if !filepath.IsAbs(g) {
		g = filepath.Join(repoRoot, g)
	}
	return filepath.Clean(g)
}

func (p *LinuxProvider) branchFromHead(gitDir string) string {
	data, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if err != nil {
		return ""
	}
	ref := strings.TrimSpace(string(data))
	if strings.HasPrefix(ref, "ref: refs/heads/") {
		return strings.TrimPrefix(ref, "ref: refs/heads/")
	}
	return detachedBranchLabel
}

// workingTreeClean runs a strictly read-only `git status --porcelain`.
func (p *LinuxProvider) workingTreeClean(ctx context.Context, repoRoot string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, p.statusTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, p.gitBin,
		"-c", "color.ui=never",
		"-C", repoRoot,
		"--no-pager",
		"status", "--porcelain",
	)
	cmd.Env = gitSafeEnv()

	out, err := cmd.Output()
	if err != nil {
		return false, err
	}
	return len(strings.TrimSpace(string(out))) == 0, nil
}

// gitSafeEnv strips inherited Git variables that would redirect the command to
// a different repository and prevents prompts or optional lock files.
func gitSafeEnv() []string {
	base := os.Environ()
	env := make([]string, 0, len(base)+3)
	for _, kv := range base {
		key := kv
		if i := strings.IndexByte(kv, '='); i >= 0 {
			key = kv[:i]
		}
		if strings.HasPrefix(key, "GIT_") {
			continue
		}
		env = append(env, kv)
	}
	return append(env,
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
	)
}
