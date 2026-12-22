compila
testa_go
caso "5 tempos" $'5\n9 2 7 4 5' "Mediana: 5.00
Podio: [9 7 5]
Na ordem lida: [9 2 7 4 5]"
caso "2 tempos" $'2\n1 2' "Mediana: 1.50
Podio: [2 1]
Na ordem lida: [1 2]"
caso "sem dados" 0 "Sem dados"
