compila
testa_go ./...
caso "exemplo do enunciado" $'3\n4\n3\n5\n4' "3: 9 (calculado)
4: 16 (calculado)
3: 9 (cache)
descartado: 4
5: 25 (calculado)
descartado: 3
4: 16 (calculado)"
