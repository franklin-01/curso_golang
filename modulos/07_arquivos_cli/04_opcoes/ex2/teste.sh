compila
espera "de 1 a 3" "7 x 1 = 7
7 x 2 = 14
7 x 3 = 21" -ate 3 7
espera "soma de 5 a 6" "7 + 5 = 12
7 + 6 = 13" -op soma -de 5 -ate 6 7
roda 2
verifica "por padrao, vai ate 10" test "$(wc -l <<<"$SAIDA")" -eq 10
espera_erro "sem o numero" 2 '^Uso: tabuada \[opcoes\] NUMERO$'
verifica "o uso lista as opcoes" grep -q -- '-ate' <<<"$ERRO"
espera_erro "numero invalido" 2 '^Uso: tabuada' x
espera_erro "operacao invalida" 2 '^Uso: tabuada' -op raiz 7
espera_erro "de maior que ate" 2 '^Uso: tabuada' -de 5 -ate 2 7
