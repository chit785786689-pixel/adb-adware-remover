#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"
mkdir -p dist

echo "==> Running Go tests..."
go test -v ./...

echo "==> Building Windows 64-bit portable executable (GUI mode, no black console)..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w -H windowsgui" \
  -o dist/ADB-Adware-Remover.exe .

echo "==> Building Linux test binary (for local verification)..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" \
  -o dist/adb-adware-remover-linux .

echo "==> Creating Windows release ZIP..."
python3 - <<'PY'
import zipfile, os
zip_path = "dist/ADB-Adware-Remover-Windows.zip"
with zipfile.ZipFile(zip_path, "w", zipfile.ZIP_DEFLATED) as zf:
    zf.write("dist/ADB-Adware-Remover.exe", "ADB-Adware-Remover/ADB-Adware-Remover.exe")
    zf.write("README_MY.txt", "ADB-Adware-Remover/README_MY.txt")
print(f"Created {zip_path} ({os.path.getsize(zip_path):,} bytes)")
PY

ls -lh dist/
