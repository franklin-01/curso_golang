arquivo_contem laboratorio/ambiente/versao.txt '^go version go[0-9]' "versao.txt esta correto"
verifica "sistema.txt esta correto" \
    test "$(limpa 2>/dev/null <laboratorio/ambiente/sistema.txt)" = "$(go env GOOS GOARCH GOROOT)"
arquivo_contem laboratorio/ajuda/println.txt '^func Println\(' "println.txt tem a ajuda de fmt.Println"
arquivo_contem laboratorio/ajuda/print.txt '^func Print\(' "print.txt tem a ajuda de fmt.Print"
linhas=$(grep -c '[^[:space:]]' laboratorio/leia.txt 2>/dev/null)
verifica "leia.txt tem pelo menos 3 linhas" test "${linhas:-0}" -ge 3
