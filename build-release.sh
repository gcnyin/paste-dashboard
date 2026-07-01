#!/usr/bin/env bash
set -e

VERSION="1.0.0"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
OUTPUT_DIR="$SCRIPT_DIR/releases"

# Parse optional OS/ARCH argument
TARGET="$1"  # e.g. windows/amd64

ALL_PLATFORMS=(
  "linux/amd64"
  "linux/arm64"
  "darwin/amd64"
  "darwin/arm64"
  "windows/amd64"
  "windows/arm64"
)

if [ -n "$TARGET" ]; then
  # Validate the target is in the supported list
  VALID=0
  for p in "${ALL_PLATFORMS[@]}"; do
    if [ "$p" = "$TARGET" ]; then
      VALID=1
      break
    fi
  done
  if [ "$VALID" -ne 1 ]; then
    echo "Unsupported platform: $TARGET"
    echo "Supported: ${ALL_PLATFORMS[*]}"
    exit 1
  fi
  PLATFORMS=("$TARGET")
else
  PLATFORMS=("${ALL_PLATFORMS[@]}")
fi

echo "=== Paste Dashboard v$VERSION Build ==="
echo ""

# Step 1: Build frontend
echo "[1/3] Building frontend..."
cd "$SCRIPT_DIR/frontend"
if [ ! -d node_modules ]; then
  npm install
fi
npm run build --silent
echo "  Frontend built."

# Step 2: Cross-compile Go backend
echo "[2/3] Cross-compiling backend..."
mkdir -p "$OUTPUT_DIR"

for PLATFORM in "${PLATFORMS[@]}"; do
  GOOS="${PLATFORM%/*}"
  GOARCH="${PLATFORM#*/}"

  BIN_NAME="paste-dashboard"
  ARCHIVE_NAME="paste-dashboard-v${VERSION}-${GOOS}-${GOARCH}"
  DIR_NAME="$OUTPUT_DIR/$ARCHIVE_NAME"

  if [ "$GOOS" = "windows" ]; then
    BIN_NAME="paste-dashboard.exe"
    ARCHIVE_NAME="paste-dashboard-v${VERSION}-${GOOS}-${GOARCH}"
  fi

  echo "  Building $GOOS/$GOARCH ..."

  mkdir -p "$DIR_NAME"
  cp -r "$SCRIPT_DIR/frontend/dist" "$DIR_NAME/dist"
  cp "$SCRIPT_DIR/README.md" "$DIR_NAME/"

  cd "$SCRIPT_DIR/backend"
  GOOS=$GOOS GOARCH=$GOARCH CGO_ENABLED=0 go build -o "$DIR_NAME/$BIN_NAME" .

  # Package
  cd "$OUTPUT_DIR"
  if [ "$GOOS" = "windows" ]; then
    zip -r "${ARCHIVE_NAME}.zip" "$ARCHIVE_NAME" > /dev/null 2>&1
    echo "    → $OUTPUT_DIR/${ARCHIVE_NAME}.zip"
  else
    tar czf "${ARCHIVE_NAME}.tar.gz" "$ARCHIVE_NAME" > /dev/null 2>&1
    echo "    → $OUTPUT_DIR/${ARCHIVE_NAME}.tar.gz"
  fi
  rm -rf "$DIR_NAME"
done

echo ""
echo "[3/3] Done! Packages created in: $OUTPUT_DIR"
ls -lh "$OUTPUT_DIR"/*.tar.gz "$OUTPUT_DIR"/*.zip 2>/dev/null
