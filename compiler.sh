#!/bin/sh
set -e
root=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
export PATH="${HOME}/mingw-root/usr/bin:$(go env GOPATH)/bin:${PATH}"
export CC=x86_64-w64-mingw32-gcc
export CXX=x86_64-w64-mingw32-g++
export CGO_ENABLED=1
cd "${root}/apps"
cp -f appicon.png build/appicon.png
rm -f build/windows/icon.ico
wails build -platform windows/amd64
cp -f build/bin/MultiWorker.exe "${root}/PC/MultiWorker.exe"
if [ -d /mnt/c/Users/espin/MultiWorker ]; then
  cp -f build/bin/MultiWorker.exe /mnt/c/Users/espin/MultiWorker/MultiWorker.exe
fi
echo "MultiWorker.exe est prêt."
