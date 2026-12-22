esperado="BILHETE DE ONIBUS
-----------------
Origem:	Recife
Destino:	Natal
Poltrona: 12
Boa viagem!"
compila
exata "$esperado"
exige 'Println\("Poltrona:", *12\)' "o numero da poltrona foi separado por virgula"
verifica "os comentarios dos 5 passos continuam no codigo" \
    test "$(grep -Ec '^[[:space:]]*// [1-5]\.' main.go)" -eq 5
formatado
verifica "o programa bilhete foi compilado" test -x bilhete
verifica "bilhete.txt tem o resultado do programa" \
    test "$(limpa 2>/dev/null <bilhete.txt)" = "$esperado"
