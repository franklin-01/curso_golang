CORRIDA=1
compila
codigo_certo
testes_do_aluno 12
cobertura 70 ./mural
cobertura 70 ./web
vet
verifica "o codigo esta formatado" test -z "$(gofmt -l .)"
arquivo_contem leia.txt 'go test' "leia.txt explica como testar"
porta_livre
sobe -porta "$PORTA" -arquivo "$TMP/m.json"
pede POST /recados -d 'autor=Ana&texto=ola'
resposta "gravar um recado" 303
pede GET /
resposta "o recado aparece" 200 ola "<strong>Ana</strong>"
para
verifica "encerra com SIGTERM e codigo 0" test "$CODIGO" = 0
verifica "mostra Encerrado" grep -q '^Encerrado$' "$TMP/servidor.txt"
sobe -porta "$PORTA" -arquivo "$TMP/m.json"
pede GET /
resposta "o recado continua depois de reiniciar" 200 ola
espera_erro "a porta esta ocupada" 1 '^Erro: listen tcp' -porta "$PORTA" -arquivo "$TMP/n.json"
