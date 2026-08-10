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
