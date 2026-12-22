CORRIDA=1
compila
exige 'chan ' "usa canais"
espera "exemplo do enunciado" "projeto/a.txt:3: TODO: arrumar
projeto/sub/b.txt:1: isto e um TODO
projeto/sub/b.txt:3: outro TODO" -n 4 TODO projeto
espera "com um trabalhador" "projeto/a.txt:2: segunda" -n 1 segunda projeto
espera "nada encontrado" "" xyz projeto
g="$TMP/grande"; mkdir -p "$g"; certo=
for i in $(seq 100 160); do printf 'x\nalvo %s\n' "$i" >"$g/f$i.txt"; certo+="$g/f$i.txt:2: alvo $i"$'\n'; done
espera "61 arquivos, sempre em ordem" "${certo%$'\n'}" -n 8 alvo "$g"
ln -s "$g/nao-existe" "$g/f000.txt"
espera_erro "um arquivo que nao abre" 1 '^Erro: open .*f000\.txt' alvo "$g"
verifica "a busca continua depois do erro" test "$(wc -l <<<"$SAIDA")" -eq 61
espera_erro "pasta que nao existe" 1 '^Erro: .*nada' x nada
espera_erro "-n invalido" 2 '^Erro: -n deve ser maior que zero$' -n 0 x projeto
espera_erro "sem argumentos" 2 '^Uso: procurar \[-n N\] TEXTO PASTA$'
