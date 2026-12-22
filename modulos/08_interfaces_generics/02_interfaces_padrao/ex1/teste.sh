compila
testa_go
pasta_limpa
certo="cafe: 2 x 15 = 30
pao: 1 x 8 = 8
Total: 38"
exata "$certo"
verifica "recibo.txt tem o mesmo conteudo" test "$(cat recibo.txt 2>/dev/null)" = "$certo"
