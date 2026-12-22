if [[ ! -f construir.sh ]]; then
    falha "o arquivo construir.sh nao existe"
    exit 1
fi
arquivo_contem construir.sh '^#!/bin/(ba)?sh|^#!/usr/bin/env bash' "a primeira linha diz quem executa"
arquivo_contem construir.sh 'set -[a-z]*e' "para no primeiro erro (set -e)"
# Trabalha em uma copia, para nao mexer na sua pasta.
mkdir "$TMP/c"
cp go.mod main.go main_test.go construir.sh "$TMP/c"
cd "$TMP/c"
bash construir.sh >"$TMP/s" 2>"$TMP/e"
codigo=$?
verifica "sem argumento, codigo 1 e nada construido" test "$codigo" = 1 -a ! -e dist/SHA256SUMS
verifica "sem argumento, mostra a forma de usar no stderr" test -s "$TMP/e"
bash construir.sh 1 2 >/dev/null 2>&1
verifica "com dois argumentos, codigo 1" test $? = 1
mkdir -p dist
echo velho >dist/loja-0.9-linux-amd64
verifica "constroi a versao 1.2.0" bash construir.sh 1.2.0
verifica "a pasta dist tem os 3 arquivos, e so eles" test "$(ls dist | tr '\n' ' ')" = "SHA256SUMS loja-1.2.0-linux-amd64 loja-1.2.0-linux-arm64 "
verifica "as somas conferem" bash -c 'cd dist && sha256sum -c SHA256SUMS && test "$(wc -l <SHA256SUMS)" = 2'
for a in amd64 arm64; do
    go version -m "dist/loja-1.2.0-linux-$a" >"$TMP/m" 2>&1
    verifica "$a: o processador esta certo" grep -q "GOARCH=$a" "$TMP/m"
    verifica "$a: foi feito com CGO_ENABLED=0" grep -q 'CGO_ENABLED=0' "$TMP/m"
    verifica "$a: foi feito com -trimpath" grep -q 'trimpath=true' "$TMP/m"
done
"dist/loja-1.2.0-linux-$(go env GOARCH)" >"$TMP/s" 2>&1
verifica "o executavel sabe a versao" grep -qx 'loja 1.2.0 42' "$TMP/s"
sed -i 's/2 \* n/3 * n/' main.go
bash construir.sh 1.3.0 >/dev/null 2>&1
codigo=$?
verifica "com um teste que falha, o script falha" test "$codigo" != 0
verifica "e nao ha executaveis da versao 1.3.0" test ! -e dist/loja-1.3.0-linux-amd64
