#!/bin/sh
set -e
root=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
export PATH="${HOME}/mingw-root/usr/bin:$(go env GOPATH)/bin:${PATH}"
export CC=x86_64-w64-mingw32-gcc
export CXX=x86_64-w64-mingw32-g++
export CGO_ENABLED=1
cd "${root}/apps"
asm=""
for candidate in \
  /mnt/c/Users/espin/MultiWorker/libraries/org/ow2/asm/asm/9.5/asm-9.5.jar \
  "${root}/apps/pdcfix/asm-9.5.jar"
do
  if [ -f "${candidate}" ]; then
    asm="${candidate}"
    break
  fi
done
if [ -z "${asm}" ]; then
  echo "ASM introuvable, le correctif MultiPaper n'est pas compilé." >&2
  exit 1
fi
rm -rf "${root}/apps/pdcfix/classes"
mkdir -p "${root}/apps/pdcfix/classes"
javac --release 17 -cp "${asm}" -d "${root}/apps/pdcfix/classes" "${root}/apps/pdcfix/PdcFix.java"
python3 - "${asm}" "${root}/apps/pdcfix/classes" << 'PY'
import sys, zipfile
from pathlib import Path
asm, root = Path(sys.argv[1]), Path(sys.argv[2])
with zipfile.ZipFile(asm) as z:
    for info in z.infolist():
        name = info.filename
        if name.startswith("META-INF/") or name.endswith("/"):
            continue
        dest = root / name
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_bytes(z.read(name))
(root / "MANIFEST.MF").write_text(
    "Manifest-Version: 1.0\nPremain-Class: mw.PdcFix\nCan-Redefine-Classes: false\nCan-Retransform-Classes: false\n\n"
)
PY
jar cfm "${root}/apps/pdcfix/pdcfix.jar" "${root}/apps/pdcfix/classes/MANIFEST.MF" -C "${root}/apps/pdcfix/classes" .
rm -rf "${root}/apps/pdcfix/classes"
cp -f appicon.png build/appicon.png
rm -f build/windows/icon.ico
wails build -platform windows/amd64
cp -f build/bin/MultiWorker.exe "${root}/PC/MultiWorker.exe"
cd "${root}/apps/update"
wails build -platform windows/amd64
cp -f build/bin/Update.exe "${root}/PC/Update.exe"
if [ -d /mnt/c/Users/espin/MultiWorker ]; then
  cp -f "${root}/apps/build/bin/MultiWorker.exe" /mnt/c/Users/espin/MultiWorker/MultiWorker.exe
  cp -f build/bin/Update.exe /mnt/c/Users/espin/MultiWorker/Update.exe
fi
echo "MultiWorker.exe est prêt."
