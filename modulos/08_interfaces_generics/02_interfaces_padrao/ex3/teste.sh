compila
exige 'io\.Copy\(' "usa io.Copy"
proibe 'NewScanner|ReadAll' "nao usa Scanner nem ReadAll"
pasta_limpa
printf 'um\ndois' >certo
echo antigo >a.txt
timeout 5 "$TMP/programa" a.txt b.txt <certo >tela
verifica "a tela recebe uma copia exata" cmp certo tela
verifica "a.txt foi substituido" cmp certo a.txt
verifica "b.txt recebe uma copia exata" cmp certo b.txt
printf '+\n' | timeout 5 "$TMP/programa" -a a.txt >/dev/null
verifica "-a acrescenta no fim" test "$(cat a.txt)" = $'um\ndois+'
verifica "sem arquivos, so copia" test "$(echo x | timeout 5 "$TMP/programa")" = x
espera_erro "arquivo que nao abre" 1 '^Erro: open nada/x' nada/x
