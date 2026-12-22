compila
testa_go
caso "duas linhas" $'10 20 abc\n5 7.5' "Soma: 35
Numeros: 3
Invalidos: abc, 7.5"
caso "sem invalidos" $'1 2\n\n3' "Soma: 6
Numeros: 3
Invalidos: nenhum"
