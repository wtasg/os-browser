#!/usr/bin/env bash
set -e

# Change directory to project root
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_ROOT"

EXECUTE=false

for arg in "$@"; do
  case "$arg" in
    --execute)
      EXECUTE=true
      ;;
    --dry-run)
      EXECUTE=false
      ;;
    --help|-h)
      echo "Usage: $0 [--dry-run | --execute]"
      echo "  --dry-run  (default) Print test suite commands without executing them."
      echo "  --execute  Run Go unit tests, typecheck, production build, and E2E suite."
      exit 0
      ;;
    *)
      echo "Unknown option: $arg"
      echo "Use --help for usage instructions."
      exit 1
      ;;
  esac
done

if [ "$EXECUTE" = false ]; then
  echo "=========================================="
  echo " [DRY RUN] Run os-browser Test Suites"
  echo "=========================================="
  echo "Would execute the following test suites:"
  echo "  1. Go Backend Unit Tests:       go test ./..."
  echo "  2. TypeScript Type Check:       npm run typecheck"
  echo "  3. Frontend Production Build:   npm run build"
  echo "  4. Playwright End-to-End Suite: npm run test:e2e"
  echo ""
  echo "To execute test suites, run:"
  echo "  ./scripts/test.sh --execute"
  echo "=========================================="
  exit 0
fi

echo "=========================================="
echo " Running os-browser Test Suites"
echo "=========================================="

echo "==> 1. Running Go backend unit tests..."
go test ./...

echo "==> 2. Running TypeScript type check..."
npm run typecheck

echo "==> 3. Building frontend bundle..."
npm run build

echo "==> 4. Running Playwright end-to-end suite..."
npm run test:e2e

echo "=========================================="
echo " All test suites passed successfully!"
echo "=========================================="
