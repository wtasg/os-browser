# Step 02: Backend Configuration

## Objective

Implement the environment-driven configuration package for the backend so all later server components read settings from `.env` and safe defaults.

## References

- plan.md: §37 (Configuration), §1 (Technology Stack), §42 (Initial Application Flow)

## Prerequisites

- plans/step_01.md (repository scaffold)

## Tasks

1. Create `src/server/config/config.go`:
   - Structs for `Config`, `Database`, `Server`, `Client`, `Filesystem`.
   - Load from environment variables using the names in plan.md §37.
   - Support a `.env` file loader (a tiny parser; do not add a heavyweight dependency unless justified).
   - Parse `DATABASE_PORT`, `SERVER_PORT`, `CLIENT_PORT` as integers with sensible defaults (`5432`, `25001`, `25002`).
   - `FILESYSTEM_ROOT`: empty means "use current user's home directory". Never require the user to hard-code `/home/<username>`.

2. Determine the home directory:
   - Use `os.UserHomeDir()` as the default root.
   - Log (without secrets) the resolved root.

3. Validation:
   - Reject invalid ports.
   - Reject a configured filesystem root that does not exist.
   - Never log database passwords.

4. Add unit tests for defaults, overrides, and validation errors.

## Acceptance Criteria

- `config.Load()` returns correct values from `.env` or defaults.
- Empty `FILESYSTEM_ROOT` resolves to the current user's home directory.
- Invalid configuration produces structured errors, not panics.
- No credentials are logged or printed.

---

## Addendum (post-execution): `.gitignore` swallowed the `src/server/` tree

### The symptom

After implementing `src/server/config/config.go` and `config_test.go`, `git status` reported a **clean working tree** — the new files did not appear as untracked, and a subsequent commit contained no backend code. The source files existed on disk but were invisible to git.

### The implementation problem

Two ordinary decisions combined into a silent, dangerous failure:

1. **`go build ./...` produced a root-level binary named `server`.** When `go build` is run without `-o` and resolves to a single main package (`src/server/cmd/server`), it writes the executable into the current directory using the package's base name — i.e. `./server`. That is a build artifact that must be ignored.

2. **The ignore rule for that binary was written as a bare `server`.** In `.gitignore` syntax, a pattern with **no leading slash** is *unanchored*: it matches any file **or directory** with that name at any depth. `server` therefore matched the entire `src/server/` directory (and would have matched `server` anywhere else, e.g. a `server/` subfolder of `src/client/`). The whole backend source tree became git-ignored.

This is an implementation problem, not a git quirk: the chosen binary name collided with the chosen source directory name, and the naive ignore rule that "fixed" it made the collision worse by hiding source code from version control — the worst possible failure mode, because nothing *looked* wrong.

### The solution

- **Name the binary `server.exe` on every platform, including Linux.** Linux does not care about file extensions, so `./server.exe` runs identically. The `.exe` suffix makes the artifact name unambiguous and prevents the binary name from ever colliding with the `src/server/` source tree.
- **Standardize the build command** to always name the output explicitly:

  ```bash
  go build -o server.exe ./src/server/cmd/server
  ```

  This works regardless of how many main packages exist or what directory the build is run from. `go run ./src/server/cmd/server` (dev workflow) is unaffected — it never writes a binary to the working directory.
- **Rewrite the ignore rules** to be anchored and extension-based:

  ```gitignore
  /bin/server.exe
  /src/server/cmd/server/server.exe
  *.exe
  ```

  Leading `/` anchors the rule to the repository root; `*.exe` catches any leftover build outputs. The bare `server` pattern is deleted, with a comment explaining why.

### Verification of the fix

```bash
$ go build -o server.exe ./src/server/cmd/server
$ ./server.exe        # os-browser server stub ; exit 0
$ git check-ignore -v server.exe src/server/config/config.go
.gitignore:21:*.exe    server.exe        # ignored (correct)
# src/server/config/config.go -> NOT ignored (no output)
$ git status --short
 M .gitignore
 ?? src/server/                          # backend tree now visible
```

### Lesson

- Never ignore a compiled binary with a bare, unanchored name that could collide with a source directory.
- Always build with an explicit `-o` target so the artifact name is deterministic and extension-distinct from source paths.
- After adding ignore rules, re-check with `git status` (or `git check-ignore`) that the intended source files are still tracked.
