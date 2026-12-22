compila
testa_go
caso "7 3 9 3, procurar 3" $'4\n7 3 9 3\n3' "Menor: 3
Maior: 9
Posicao: 1"
caso "numero que nao esta na lista" $'2\n5 5\n8' "Menor: 5
Maior: 5
Posicao: -1"
caso "lista vazia" 0 "Lista vazia"
