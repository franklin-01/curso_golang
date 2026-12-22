esperado="caderno          37.50
caneta           14.00
Total            51.50
Linhas ignoradas: 3"
compila
testa_go
caso "o arquivo vendas.txt" "$(cat vendas.txt)" "$esperado"
verifica "relatorio.txt tem o relatorio" test "$(limpa 2>/dev/null <relatorio.txt)" = "$esperado"
