campo() { sed -n "s/^$1=//p" ficha.txt 2>/dev/null | limpa; }
verifica "o arquivo ficha.txt existe" test -f ficha.txt
verifica "SISTEMA esta correto" test "$(campo SISTEMA)" = "$(go env GOOS)"
verifica "PROCESSADOR esta correto" test "$(campo PROCESSADOR)" = "$(uname -m)"
verifica "PASTA_DO_GO esta correta" test "$(campo PASTA_DO_GO)" = "$(go env GOROOT)"
arquivo_contem modelo.txt '^SISTEMA=[[:space:]]*$' "o modelo continua vazio"
