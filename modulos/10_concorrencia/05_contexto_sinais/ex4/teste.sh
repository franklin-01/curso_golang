CORRIDA=1
compila
vet
exige 'signal\.' "trata os sinais"
pasta_limpa
sinal() { # sinal segundos argumentos...   manda o sinal depois do tempo
    SAIDA=$(timeout --foreground --preserve-status -k 3 -s "$1" "$2" "$TMP/programa" "${@:3}" 2>&1 </dev/null)
    CODIGO=$?
}
espera "conta ate o fim" "1
2
3
Terminado" -ate 3 -intervalo 20ms
verifica "nao sobra progresso.json" test ! -e progresso.json
sinal INT 1 -ate 9 -intervalo 400ms
verifica "Ctrl+C pausa a contagem" test "$SAIDA" = $'1\n2\nPausado em 2'
verifica "o codigo de saida e 0" test "$CODIGO" -eq 0
verifica "o progresso foi gravado" grep -Eq '"atual": *2' progresso.json
espera "continua de onde parou" "3
4
Terminado" -ate 4 -intervalo 20ms
inicio=$(date +%s%N)
sinal TERM 0.3 -ate 9 -intervalo 9s
fim=$(date +%s%N)
verifica "SIGTERM tambem pausa" test "$SAIDA" = "Pausado em 0"
verifica "para na hora, sem esperar o intervalo" test $(((fim - inicio) / 1000000)) -lt 2500
echo '{' >progresso.json
espera_erro "progresso corrompido" 1 '^Erro: ' -ate 3 -intervalo 1ms
verifica "o arquivo corrompido nao foi apagado" test -s progresso.json
espera_erro "sem -ate" 2 '^Erro: -ate deve ser maior que zero$'
