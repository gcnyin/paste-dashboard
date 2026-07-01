#!/usr/bin/env bash
set -e

echo "=== Paste Dashboard ==="
echo ""

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

# Step 1: Build frontend
echo "[1/2] Building frontend..."
cd "$SCRIPT_DIR/frontend"
if [ ! -d node_modules ]; then
    npm install
fi
npm run build --silent
echo "  Frontend built to frontend/dist/"

# Step 2: Build and start Go backend
echo "[2/2] Starting server on http://localhost:6001 ..."
cd "$SCRIPT_DIR/backend"
go build -o paste-dashboard .
exec ./paste-dashboard
