compila ./ola
formatado ola/main.go
if executa ""; then
    verifica "o programa diz o nome" grep -Eq '^Ola! Meu nome e [^ .]' <<<"$SAIDA"
    verifica "o programa diz o sistema" grep -Eq '^Eu uso o sistema [^ .]' <<<"$SAIDA"
    verifica "o programa diz o objetivo" grep -Eq '^Meu objetivo e [^ .]' <<<"$SAIDA"
    verifica "o programa compilado ola funciona e esta atualizado" \
        test "$(cd ola && timeout 5 ./ola 2>/dev/null | limpa)" = "$SAIDA"
    verifica "saida.txt tem o resultado do programa" \
        test "$(limpa 2>/dev/null <ola/saida.txt)" = "$SAIDA"
fi
arquivo_contem ola/leia.txt 'go build' "leia.txt explica como compilar"
arquivo_contem ola/leia.txt '\./ola' "leia.txt explica como executar"
