compila
if executa ""; then
    verifica "a primeira linha e o nome da tarefa" \
        grep -Eq '^[^0-9 ]' <<<"$(echo "$SAIDA" | head -n 1)"
    numeros=$(echo "$SAIDA" | sed -n 's/^\([0-9][0-9]*\)\. [^ ].*/\1/p')
    total=$(echo "$numeros" | grep -c .)
    verifica "ha pelo menos 5 passos numerados" test "$total" -ge 5
    verifica "os numeros estao em ordem" test "$numeros" = "$(seq 1 "$total")"
fi
