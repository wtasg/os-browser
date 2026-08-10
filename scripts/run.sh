#!/usr/bin/env bash
set -e

# Change directory to project root
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_ROOT"

# Ensure build artifacts exist / are up to date
"$PROJECT_ROOT/scripts/build.sh"

echo ""
echo "=========================================="
echo " Starting os-browser Services"
echo "=========================================="

# Cleanup child processes on exit/Ctrl+C
cleanup() {
  echo ""
  echo "==> Shutting down os-browser services..."
  kill $(jobs -p) 2>/dev/null || true
  wait 2>/dev/null || true
  echo "==> Stopped all services."
}
trap cleanup EXIT INT TERM

# Create .env from .env.example if missing
if [ ! -f "$PROJECT_ROOT/.env" ] && [ -f "$PROJECT_ROOT/.env.example" ]; then
  echo "==> Creating .env from .env.example..."
  cp "$PROJECT_ROOT/.env.example" "$PROJECT_ROOT/.env"
fi

# Free ports 25001 and 25002 if previously occupied
fuser -k 25001/tcp 25002/tcp 2>/dev/null || true

echo "==> Launching Go backend server (port 25001)..."
./server.exe &

echo "==> Launching SolidJS frontend server (port 25002)..."
npm run dev &

echo ""
echo "Access application at: http://localhost:25002"
echo "Press Ctrl+C to stop all services."
echo ""

# Wait for background jobs
wait
