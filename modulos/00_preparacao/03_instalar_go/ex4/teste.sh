arquivo_contem copia/VERSION '^go[0-9]' "a pasta copia tem o arquivo VERSION"
arquivo_contem lista.txt '^print\.go' "lista.txt tem os arquivos do pacote fmt"
verifica "a ultima linha de lista.txt esta correta" \
    test "$(tail -n 1 lista.txt 2>/dev/null | limpa)" = "Fim da lista"
