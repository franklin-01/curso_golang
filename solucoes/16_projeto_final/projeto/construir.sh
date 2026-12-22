#!/bin/sh
# Confere, testa e constroi os executaveis de uma versao, em dist.
set -eu

if [ $# -ne 1 ]; then
    echo "uso: $0 VERSAO" >&2
    exit 1
fi
versao=$1

go vet ./...
go test ./...

rm -rf dist
mkdir dist
export CGO_ENABLED=0 GOOS=linux
for arq in amd64 arm64; do
    echo "construindo $versao para $arq"
    GOARCH=$arq go build -trimpath -ldflags "-s -w -X main.versao=$versao" \
        -o "dist/financas-$versao-linux-$arq" .
done
cd dist
sha256sum financas-* >SHA256SUMS
echo "pronto: $(pwd)"
