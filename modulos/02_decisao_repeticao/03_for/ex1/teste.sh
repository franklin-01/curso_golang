compila
caso "ate 3" 3 "1
2
3"
caso "ate 12" 12 "$(seq 1 12)"
executa 5 && verifica "para no numero certo" test "$(echo "$SAIDA" | tail -n 1)" = 5
