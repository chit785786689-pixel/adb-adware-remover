#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"
mkdir -p dist releases

echo "==> Running Go tests..."
go test -v ./...

echo "==> Building MYM-PC v1.2 Windows 64-bit portable executable (GUI mode)..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w -H windowsgui" \
  -o dist/MYM-PC-ADB-Adware-Remover.exe .

echo "==> Building Linux test binary (for local verification)..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" \
  -o dist/adb-adware-remover-linux .

echo "==> Creating MYM-PC v1.2 Windows release ZIP..."
python3 - <<'PY'
import zipfile, os, shutil
zip_path = "dist/MYM-PC-ADB-Adware-Remover-v1.2-Windows.zip"
with zipfile.ZipFile(zip_path, "w", zipfile.ZIP_DEFLATED) as zf:
    zf.write("dist/MYM-PC-ADB-Adware-Remover.exe", "MYM-PC-ADB-Adware-Remover/MYM-PC-ADB-Adware-Remover.exe")
    zf.write("README_MY.txt", "MYM-PC-ADB-Adware-Remover/README_MY.txt")
shutil.copy2(zip_path, "releases/MYM-PC-ADB-Adware-Remover-v1.2-Windows.zip")
print(f"Created {zip_path} ({os.path.getsize(zip_path):,} bytes)")
PY

ls -lh dist/ releases/
