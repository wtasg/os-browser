# Step 14: Backend Integration Tests

## Objective

Round out backend coverage with meaningful integration tests for the API and end-to-end behavior.

## References

- plan.md: §39 (Testing), §50 (Definition of Done)

## Prerequisites

- plans/step_13.md (assembled server)

## Tasks

1. API tests via `httptest` against the router with a fake/interface-backed filesystem where the real one is not suitable:
   - Health check.
   - Filesystem root/list/stat/read happy paths (against a temp dir-backed implementation).
   - Traversal/symlink attempts return `invalid_path` errors.
   - Pagination parameters (`page`, `page_size`, cursor) behave for large listings.
   - Search and text-search endpoints return structured results.
   - Recent files: POST validates path inside root; GET returns newest-first bounded list.
   - Disks/network/git endpoints return structured JSON.

2. Filesystem tests against temp dirs (already covered in steps 04/05, extend if needed):
   - List, Stat, Read, directory handling, missing files, permission errors.

3. Git detection with temp repositories (already covered in step 08; confirm no real home dir is used).

4. Confirm no destructive endpoint exists: assert the router has no routes that delete/rename/move/create/write files (plan.md §21, §47).

## Acceptance Criteria

- `go test ./src/server/...` passes in a clean environment.
- Path traversal and symlink escapes are covered.
- No test modifies the real user's home directory.
- Full Definition-of-Done backend items pass (plan.md §50).
