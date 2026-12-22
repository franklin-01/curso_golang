dependencias
codigo_certo
testes_do_aluno 20
for p in tarefa banco api cliente; do cobertura 70 "./$p"; done
vet
verifica "o codigo esta formatado" test -z "$(gofmt -l .)"
arquivo_contem leia.txt 'go test' "leia.txt explica como testar"
compila ./cmd/tarefas
cp "$TMP/programa" "$TMP/tarefas"
compila ./cmd/servidor
porta_livre
sobe -porta "$PORTA" -banco "$TMP/t.db"
mv "$TMP/programa" "$TMP/servidor"
cp --remove-destination "$TMP/tarefas" "$TMP/programa"
api=(-api "$BASE")
espera "sem tarefas" "nenhuma tarefa" "${api[@]}" listar
espera "cria" "tarefa 1 criada" "${api[@]}" nova -prazo 2026-03-10 -etiqueta urgente -etiqueta casa comprar pao
espera "cria sem opcoes" "tarefa 2 criada" "${api[@]}" nova leite
espera "lista" $'1 [ ] comprar pao (2026-03-10) #casa #urgente\n2 [ ] leite' "${api[@]}" listar
espera "marca como feita" "tarefa 1 feita" "${api[@]}" feita 1
espera "lista o que falta" "2 [ ] leite" "${api[@]}" listar
espera "lista todas" $'1 [x] comprar pao (2026-03-10) #casa #urgente\n2 [ ] leite' "${api[@]}" listar -todas
espera "lista por etiqueta" "1 [x] comprar pao (2026-03-10) #casa #urgente" "${api[@]}" listar -todas -etiqueta casa
espera "apaga" "tarefa 1 apagada" "${api[@]}" apagar 1
espera_erro "apaga de novo" 1 '^Erro: .*nao existe' "${api[@]}" apagar 1
espera_erro "prazo invalido" 1 '^Erro: .*prazo' "${api[@]}" nova -prazo ontem x
espera_erro "comando desconhecido" 2 '^Erro: ' "${api[@]}" dancar
espera_erro "sem titulo" 2 '^Erro: ' "${api[@]}" nova
for i in $(seq 30); do curl -s -d "{\"titulo\":\"t$i\"}" "$BASE/tarefas" >/dev/null; done
roda "${api[@]}" listar
verifica "listar percorre todas as paginas" test "$(wc -l <<<"$SAIDA")" -eq 31
para INT
verifica "o servidor encerra com Ctrl+C e codigo 0" test "$CODIGO" = 0
espera_erro "sem servidor" 1 '^Erro: ' "${api[@]}" listar
cp --remove-destination "$TMP/servidor" "$TMP/programa"
sobe -porta "$PORTA" -banco "$TMP/t.db"
pede GET /tarefas/2
resposta "as tarefas continuam depois de reiniciar" 200 '"leite"'
