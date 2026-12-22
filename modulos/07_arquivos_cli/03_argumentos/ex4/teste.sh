compila
verifica "le linha por linha, sem ReadFile" bash -c '! grep -q ReadFile main.go'
pasta_limpa
printf 'inicio\ntudo bem\nErro no banco\n' >app.log
printf 'sem erros\nfim\n' >web.log
espera "dois arquivos" "app.log:3: Erro no banco
web.log:1: sem erros" erro app.log web.log
roda xyz app.log
verifica "sem resultado, sai com o codigo 1" test "$CODIGO" -eq 1
verifica "sem resultado, nao mostra nada" test -z "$SAIDA$ERRO"
espera_erro "arquivo que nao abre" 2 'open nada: no such file' FIM nada web.log
verifica "a busca continua nos outros arquivos" test "$SAIDA" = "web.log:2: fim"
espera_erro "sem argumentos" 2 '^Uso: procurar TEXTO \[ARQUIVO\.\.\.\]$'
SAIDA=$(timeout 5 "$TMP/programa" erro <app.log)
verifica "le da entrada quando nao ha arquivos" test "$SAIDA" = "3: Erro no banco"
