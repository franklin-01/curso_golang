compila
pasta_limpa
seq 20 >n.txt
espera "por padrao, 10 linhas" "$(seq 10)" n.txt
espera "um pedaco numerado" "   2  2
   3  3" -inicio 2 -linhas 2 -numerar n.txt
espera "passa do fim sem erro" "$(seq 19 20)" -inicio 19 n.txt
SAIDA=$(seq 5 | timeout 5 "$TMP/programa" -linhas 2)
verifica "le da entrada" test "$SAIDA" = $'1\n2'
SAIDA=$(yes linha | timeout 5 "$TMP/programa" -linhas 1)
verifica "para de ler depois da ultima linha" test "$SAIDA" = linha
espera_erro "linhas menor que 1" 2 '^Uso: espiar \[opcoes\] \[ARQUIVO\]$' -linhas 0 n.txt
espera_erro "dois arquivos" 2 '^Uso: espiar' n.txt n.txt
espera_erro "arquivo que nao existe" 1 '^Erro: open nada: ' nada
