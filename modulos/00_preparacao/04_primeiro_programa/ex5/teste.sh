compila ./cartao
formatado cartao/main.go
if executa ""; then
    verifica "o cartao tem pelo menos 5 linhas" test "$(echo "$SAIDA" | wc -l)" -ge 5
    verifica "a primeira e a ultima linha sao iguais" \
        test "$(echo "$SAIDA" | head -n 1)" = "$(echo "$SAIDA" | tail -n 1)"
    verifica "cartao.txt tem o resultado do programa" \
        test "$(limpa 2>/dev/null <cartao.txt)" = "$SAIDA"
fi
