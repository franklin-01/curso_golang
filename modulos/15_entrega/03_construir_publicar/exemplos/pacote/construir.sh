#!/bin/sh
set -eu
if [ $# -ne 1 ]; then
    echo "uso: $0 VERSAO" >&2
    exit 1
fi
versao=$1
export CGO_ENABLED=0 GOOS=linux
mkdir -p dist
for arq in amd64 arm64; do
    echo "construindo para $arq"
    GOARCH=$arq go build -trimpath -ldflags "-s -w -X main.versao=$versao" -o "dist/pacote-$arq" .
done
cd dist
sha256sum pacote-* >SHA256SUMS
cat SHA256SUMS
