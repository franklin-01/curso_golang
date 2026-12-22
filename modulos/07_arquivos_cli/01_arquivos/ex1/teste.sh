compila
exata "O gopher acorda cedo,
compila sem reclamar,
e guarda no disco o segredo
que amanha vai recordar.
Linhas: 4"
pasta_limpa
caso "avisa quando o arquivo nao existe" "" "Erro: open poema.txt: no such file or directory"
verifica "nao conta as linhas depois do erro" test "$(grep -c Linhas <<<"$SAIDA")" -eq 0
printf 'so uma\n' >poema.txt
exata "so uma
Linhas: 1"
