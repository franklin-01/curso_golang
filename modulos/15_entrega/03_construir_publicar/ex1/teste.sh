testa_go
verifica "compila com -ldflags" go build -ldflags "-X main.versao=3.2.1" -o "$TMP/programa" .
s=$("$TMP/programa")
verifica "o programa mostra: $s" grep -Eq "^loja 3\.2\.1 .*$(go env GOVERSION) $(go env GOOS)/$(go env GOARCH)$" <<<"$s"
