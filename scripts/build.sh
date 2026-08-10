#!/usr/bin/env bash
set -e

# Change directory to project root
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_ROOT"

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
