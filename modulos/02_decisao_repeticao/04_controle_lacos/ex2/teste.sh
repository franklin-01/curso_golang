compila
caso "3 por 5" $'3\n5' "Desenho
*****
*****
*****"
caso "4 por 1" $'4\n1' "Desenho
*
*
*
*"
executa $'2\n3' && verifica "o numero de linhas esta certo" test "$(grep -c '^\*\*\*$' <<<"$SAIDA")" -eq 2
