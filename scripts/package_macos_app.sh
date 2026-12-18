#!/usr/bin/env bash
# Build a self-contained native macOS application bundle ("Assay.app")
# from the single Go binary with zero external dependencies (uses only macOS
# built-in sips, iconutil, and ad-hoc codesign).
#
# Usage:
#   bash scripts/package_macos_app.sh [--version 0.8.1] [--out ./dist] [--install]
set -euo pipefail

VERSION="$(git -C "$(dirname "$0")/.." describe --tags --always --dirty 2>/dev/null || echo dev)"
OUT_DIR="./dist"
INSTALL_LOCAL=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version) VERSION="$2"; shift 2 ;;
    --out) OUT_DIR="$2"; shift 2 ;;
    --install) INSTALL_LOCAL=1; shift ;;
    *) echo "unknown flag: $1" >&2; exit 2 ;;
  esac
done

VERSION="${VERSION#v}"
ROOT="$(cd "$(dirname "$0")/.." && pwd -P)"
mkdir -p "$OUT_DIR"
OUT_ABS="$(cd "$OUT_DIR" && pwd -P)"
FINAL_BUNDLE="$OUT_ABS/Assay.app"

# Stage and sign in a local temp dir so macOS FileProvider/iCloud xattrs under
# ~/Documents or ~/Desktop never trigger "detritus not allowed" in codesign.
STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "$STAGE_DIR"' EXIT
APP_BUNDLE="$STAGE_DIR/Assay.app"
mkdir -p "$APP_BUNDLE/Contents/MacOS" "$APP_BUNDLE/Contents/Resources"

ARCH="$(uname -m)"
GOARCH="arm64"
if [[ "$ARCH" == "x86_64" ]]; then
  GOARCH="amd64"
fi

(
  cd "$ROOT"
  GOOS=darwin GOARCH="$GOARCH" CGO_ENABLED=0 \
    go build -trimpath -ldflags "-s -w -X github.com/johnwangggg/assay/internal/cli.Version=${VERSION}" \
    -o "$APP_BUNDLE/Contents/MacOS/assay" ./cmd/assay
)
chmod 755 "$APP_BUNDLE/Contents/MacOS/assay"

SHORT_VER="${VERSION#v}"
cat > "$APP_BUNDLE/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>zh_CN</string>
  <key>CFBundleDisplayName</key>
  <string>Assay</string>
  <key>CFBundleExecutable</key>
  <string>assay</string>
  <key>CFBundleIconFile</key>
  <string>AppIcon</string>
  <key>CFBundleIdentifier</key>
  <string>io.github.johnwangggg.assay</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleName</key>
  <string>Assay</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>${SHORT_VER}</string>
  <key>CFBundleVersion</key>
  <string>${SHORT_VER}</string>
  <key>LSMinimumSystemVersion</key>
  <string>12.0</string>
  <key>LSUIElement</key>
  <false/>
  <key>NSHighResolutionCapable</key>
  <true/>
</dict>
</plist>
EOF

printf 'APPL????' > "$APP_BUNDLE/Contents/PkgInfo"

# Generate a clean 1024x1024 vector-styled app icon PNG using pure Python stdlib
# and convert it into AppIcon.icns via macOS sips + iconutil.
TMP_ICON="$STAGE_DIR/iconwork"
mkdir -p "$TMP_ICON"

python3 - "$TMP_ICON/icon_1024.png" <<'PY'
import math, struct, sys, zlib

W = H = 1024
buf = bytearray(W * H * 4)

def blend(idx, r, g, b, a):
    if a <= 0:
        return
    if a >= 255:
        buf[idx:idx+4] = bytes((r, g, b, 255))
        return
    oa = buf[idx+3]
    inv = 255 - a
    buf[idx]   = (r * a + buf[idx] * inv) // 255
    buf[idx+1] = (g * a + buf[idx+1] * inv) // 255
    buf[idx+2] = (b * a + buf[idx+2] * inv) // 255
    buf[idx+3] = min(255, a + (oa * inv) // 255)

def sd_round_rect(x, y, cx, cy, hw, hh, rad):
    dx = abs(x - cx) - (hw - rad)
    dy = abs(y - cy) - (hh - rad)
    return math.hypot(max(dx, 0.0), max(dy, 0.0)) + min(max(dx, dy), 0.0) - rad

# Precompute crisp obsidian squircle + colliding dual rings + spark accent
for y in range(H):
    row_off = y * W * 4
    for x in range(W):
        d = sd_round_rect(x, y, 512.0, 512.0, 448.0, 448.0, 200.0)
        if d > 2.0:
            continue
        aa = max(0.0, min(1.0, 1.0 - (d + 0.5) / 2.0))
        # Subtle vertical obsidian gradient
        bg = int(16 + (y / H) * 14)
        idx = row_off + x * 4
        buf[idx:idx+4] = bytes((bg, bg, bg + 4, int(255 * aa)))

        # Subtle inner border ring
        if -12.0 < d < -2.0:
            blend(idx, 56, 62, 72, int(140 * aa))

        # Left ring (cool blue #58A6FF) and Right ring (neon lime #C8FF2E) colliding at center
        dl = abs(math.hypot(x - 420.0, y - 512.0) - 210.0)
        if dl < 30.0:
            ra = max(0.0, min(1.0, (28.0 - dl) / 3.0))
            blend(idx, 88, 166, 255, int(240 * ra * aa))

        dr = abs(math.hypot(x - 604.0, y - 512.0) - 210.0)
        if dr < 30.0:
            ra = max(0.0, min(1.0, (28.0 - dr) / 3.0))
            blend(idx, 200, 255, 46, int(245 * ra * aa))

        # Bright collision core diamond in the overlap center (512, 512)
        dc = abs(x - 512.0) * 1.35 + abs(y - 512.0) * 0.9
        if dc < 72.0:
            ca = max(0.0, min(1.0, (70.0 - dc) / 4.0))
            blend(idx, 255, 255, 255, int(245 * ca * aa))

def chunk(tag, data):
    return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", zlib.crc32(tag + data) & 0xffffffff)

raw = bytearray()
stride = W * 4
for y in range(H):
    raw.append(0)
    raw.extend(buf[y*stride:(y+1)*stride])

png = b"\x89PNG\r\n\x1a\n"
png += chunk(b"IHDR", struct.pack(">IIBBBBB", W, H, 8, 6, 0, 0, 0))
png += chunk(b"IDAT", zlib.compress(bytes(raw), 6))
png += chunk(b"IEND", b"")
open(sys.argv[1], "wb").write(png)
PY

ICONSET="$TMP_ICON/AppIcon.iconset"
mkdir -p "$ICONSET"
for sz in 16 32 128 256 512; do
  sips -z "$sz" "$sz" "$TMP_ICON/icon_1024.png" --out "$ICONSET/icon_${sz}x${sz}.png" >/dev/null
  sz2=$((sz * 2))
  sips -z "$sz2" "$sz2" "$TMP_ICON/icon_1024.png" --out "$ICONSET/icon_${sz}x${sz}@2x.png" >/dev/null
done
iconutil -c icns "$ICONSET" -o "$APP_BUNDLE/Contents/Resources/AppIcon.icns"

# Strip extended attributes and ad-hoc sign inside local staging so macOS
# strictly verifies the app bundle without FileProvider detritus.
xattr -cr "$APP_BUNDLE" 2>/dev/null || true
codesign --force --deep -s - "$APP_BUNDLE"
codesign --verify --deep --strict "$APP_BUNDLE"

rm -rf "$FINAL_BUNDLE"
ditto --norsrc "$APP_BUNDLE" "$FINAL_BUNDLE"
xattr -cr "$FINAL_BUNDLE" 2>/dev/null || true

echo "Built: $FINAL_BUNDLE ($VERSION, darwin/$GOARCH)"

if [[ "$INSTALL_LOCAL" -eq 1 ]]; then
  DEST_DIR="$HOME/Applications"
  mkdir -p "$DEST_DIR"
  rm -rf "$DEST_DIR/Assay.app"
  ditto --norsrc "$APP_BUNDLE" "$DEST_DIR/Assay.app"
  echo "Installed: $DEST_DIR/Assay.app"
fi
