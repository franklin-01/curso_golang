testes_do_aluno 6
cobertura 50
vet
CORRIDA=1
verifica "sem corridas" go test -race ./...
verifica "o codigo esta formatado" test -z "$(gofmt -l .)"
compila
porta_livre
a=$TMP/enviados.txt
export AVISOS_ENDERECO=localhost:$PORTA AVISOS_ARQUIVO=$a AVISOS_DEMORA=200ms AVISOS_FILA=5 AVISOS_ESPERA=0s
AVISOS_ARQUIVO='' espera_erro "sem AVISOS_ARQUIVO" 1 '^Erro: .*AVISOS_ARQUIVO'
AVISOS_DEMORA=x espera_erro "com AVISOS_DEMORA errada" 1 '^Erro: .*AVISOS_DEMORA'
AVISOS_ARQUIVO=/nao/existe/x espera_erro "com um arquivo que nao abre" 1 '^Erro: '
sobe
espera_erro "com a porta em uso" 1 '^Erro: '
pede GET /vivo
resposta "GET /vivo" 200
pede GET /pronto
resposta "GET /pronto" 200
pede POST /avisos -d '{"para":"ana","texto":""}'
resposta "sem o texto" 422
pede POST /avisos -d '{"para":'
resposta "com o JSON errado" 400
a=$(date +%s%N)
pede POST /avisos -d '{"para":"ana","texto":"um \"oi\""}'
resposta "o primeiro aviso" 202 '"id":1'
verifica "a resposta nao espera o envio" test $((($(date +%s%N) - a) / 1000000)) -lt 150
a=$AVISOS_ARQUIVO
for i in 2 3 4; do pede POST /avisos -d "{\"para\":\"bia\",\"texto\":\"$i\"}"; done
resposta "o quarto aviso" 202 '"id":4'
pede GET /metricas
resposta "GET /metricas" 200 "avisos_na_fila " "avisos_enviados "
para
verifica "encerra com o codigo 0" test "$CODIGO" = 0
verifica "todos os avisos aceitos foram enviados, em ordem" cmp -s "$a" <(printf '%s\n' '{"id":1,"para":"ana","texto":"um \"oi\""}' '{"id":2,"para":"bia","texto":"2"}' '{"id":3,"para":"bia","texto":"3"}' '{"id":4,"para":"bia","texto":"4"}')
export AVISOS_DEMORA=3s AVISOS_FILA=2 AVISOS_ESPERA=2s
sobe
for i in 1 2 3 4 5; do pede POST /avisos -d '{"para":"x","texto":"y"}'; done
resposta "com a fila cheia" 503
verifica "ha um Retry-After" grep -iq '^retry-after: [0-9]' "$TMP/cabecalhos"
verifica "o arquivo foi continuado" test "$(wc -l <"$a")" -ge 4
kill -TERM "$SERVIDOR"
sleep 0.5
pede GET /pronto
resposta "encerrando, /pronto" 503
pede GET /vivo
resposta "encerrando, /vivo" 200
a=$(date +%s%N)
para
verifica "o segundo sinal para na hora" test $((($(date +%s%N) - a) / 1000000)) -lt 1000
verifica "e o codigo nao e 0" test "$CODIGO" != 0
