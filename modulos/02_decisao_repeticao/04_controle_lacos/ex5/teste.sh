compila
caso "ate 20" 20 "Primos:
   2   3   5   7  11
  13  17  19
Quantidade: 8
Soma: 77
Maior: 19"
caso "ate 11 (linha completa)" 11 "Primos:
   2   3   5   7  11
Quantidade: 5
Soma: 28
Maior: 11"
caso "limites invalidos antes" $'1\n-7\n2' "O limite deve ser 2 ou mais
O limite deve ser 2 ou mais
Primos:
   2
Quantidade: 1
Soma: 2
Maior: 2"
executa 11 && verifica "nao ha linha em branco sobrando" test "$(grep -c '^$' <<<"$SAIDA")" -eq 0
