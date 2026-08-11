# Step 04: Path Security Tests

## Objective

Prove, with automated tests, that the filesystem boundary cannot be escaped through traversal or symlinks.

## References

- plan.md: §39 (Testing), §4 (Filesystem Security Boundary), §50 (Definition of Done)

## Prerequisites

- plans/step_03.md (path validation logic)

## Tasks

1. Create `src/server/filesystem/path_test.go` (or equivalent):
   - Test that these inputs are rejected:
     - `../`
     - `../../`
     - `../../../etc`
     - `../../../etc/passwd`
     - absolute paths such as `/etc/passwd`
     - `..%2f`, `%2e%2e%2f`, and other encoded/normalized variants
     - paths with repeated slashes, `.` components, trailing-slash tricks
   - Test that valid relative paths resolve correctly:
     - `/` → root
     - `Documents` → root/Documents
     - `Documents/report.pdf` → root/Documents/report.pdf
   - Symlink escapes: create a temp directory with a symlink pointing to `/etc` (or another location outside the temp root) and assert that access through the symlink is blocked.
   - Symlink chains, relative symlinks, and dangling symlinks handled safely (error, not escape).
   - Missing files produce clean errors (not panics).

2. Tests must use `t.TempDir()` only — never touch the real home directory (plan.md §39).

## Acceptance Criteria

- All traversal/symlink-escape tests pass.
- `go test ./src/server/...` passes.
- No test reads or writes outside its temp directory.
