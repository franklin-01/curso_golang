CORRIDA=1
compila
testa_go
exige '(^|[[:space:]])go func|wg\.Go' "usa goroutines"
espera "dois arquivos" "um.txt: 3
dois.txt: 5
Total: 8" um.txt dois.txt
espera_erro "um arquivo nao existe" 1 '^Erro: open nada.txt: no such file or directory$' um.txt nada.txt dois.txt
verifica "os outros arquivos aparecem" test "$SAIDA" = $'um.txt: 3\ndois.txt: 5\nTotal: 8'
espera_erro "sem argumentos" 2 '^Uso: contar ARQUIVO\.\.\.$'
