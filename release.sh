#!/bin/sh
set -eu
export CGO_ENABLED=0 GOARCH=amd64
out=${1:-dist}
mkdir -p "$out"
go test ./...
GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o "$out/Liberty-Studio" .
GOOS=windows go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o "$out/Liberty-Studio-windows-x64.exe" .
tar -C "$out" --owner=0 --group=0 --mtime=@0 -czf "$out/Liberty-Studio-linux-x64.tar.gz" Liberty-Studio
