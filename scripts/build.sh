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
      echo "  --dry-run  (default) Print build commands without executing them."
      echo "  --execute  Build the frontend and backend binaries."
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
  echo " [DRY RUN] Build os-browser (Frontend & Backend)"
  echo "=========================================="
  echo "Would execute the following commands:"
  echo "  1. npx tsc --noEmit"
  echo "  2. npm run build"
  echo "  3. go build -o server.exe ./src/server/cmd/server"
  echo ""
  echo "To execute building, run:"
  echo "  ./scripts/build.sh --execute"
  echo "=========================================="
  exit 0
fi

echo "=========================================="
echo " Building os-browser (Frontend & Backend)"
echo "=========================================="

echo "==> Building frontend (SolidJS / TypeScript)..."
npx tsc --noEmit
npm run build

echo "==> Building backend (Go server)..."
go build -o server.exe ./src/server/cmd/server

echo "=========================================="
echo " Build completed successfully!"
echo " Output artifacts:"
echo "   - Frontend: dist/"
echo "   - Backend:  server.exe"
echo "=========================================="
