compila
testa_go ./...
proibe 'ReadAll|ReadFile' "nao carrega tudo na memoria"
verifica "cifra a entrada" test "$(echo 'Ola, Zeca!' | "$TMP/programa" -passo 3)" = 'Rod, Chfd!'
verifica "decifra a entrada" test "$(echo 'Rod, Chfd!' | "$TMP/programa" -passo 3 -decifrar)" = 'Ola, Zeca!'
printf 'nada' >"$TMP/carta"
espera "le um arquivo, com o passo padrao" "anqn" "$TMP/carta"
espera_erro "arquivo que nao existe" 1 '^Erro: open xyz' xyz
espera_erro "dois arquivos" 2 '' a b
