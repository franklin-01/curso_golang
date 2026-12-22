dependencias
compila
testes_do_aluno 20
for p in mural contas banco web; do cobertura 65 "./$p"; done
vet
verifica "o codigo esta formatado" test -z "$(gofmt -l .)"
arquivo_contem leia.txt 'go test' "leia.txt explica como testar"
porta_livre
b=$TMP/m.db
sobe -porta "$PORTA" -banco "$b"
como() { local quem=$1; shift; pede "$@" -b "$TMP/$quem" -c "$TMP/$quem"; }
cabecalho() { grep -Eiq "$1" "$TMP/cabecalhos"; }
sem() { ! grep -Fq -- "$1" <<<"$SAIDA"; }
pede GET /
resposta "a pagina inicial, sem login" 200 /entrar /cadastro
verifica "sem login, nao ha formulario de recado" sem 'name="texto"'
verifica "ha uma Content-Security-Policy" cabecalho '^content-security-policy:.*default-src'
verifica "ha um nosniff" cabecalho '^x-content-type-options: nosniff'
pede POST /recados -d texto=oi
resposta "deixar recado sem login" 303
verifica "vai para /entrar" cabecalho '^location: /entrar'
pede POST /cadastro -d 'nome=ana&senha=curta'
resposta "cadastro com senha curta" 422 'value="ana"'
pede POST /cadastro -d 'nome=a+b&senha=cavalo+na+chuva'
resposta "cadastro com nome invalido" 422
como ana POST /cadastro -d 'nome=ana&senha=cavalo+na+chuva'
resposta "cadastro da ana" 303
verifica "o cookie tem HttpOnly e SameSite" cabecalho '^set-cookie:.*httponly.*samesite=lax'
pede POST /cadastro -d 'nome=Ana&senha=outra+senha+boa'
resposta "cadastro com um nome em uso" 422
como bia POST /cadastro -d 'nome=bia&senha=barco+no+telhado'
como ana POST /recados --data-urlencode 'texto=oi <b>pessoal</b>'
resposta "a ana deixa um recado" 303
como ana POST /recados -d texto=
resposta "recado vazio" 422
como ana GET /
resposta "a ana ve o recado, e pode apagar" 200 '&lt;b&gt;pessoal' '<strong>ana</strong>' /recados/1/apagar 'name="texto"' /sair
como bia GET /
verifica "a bia nao ve o botao de apagar" sem /recados/1/apagar
como bia POST /recados/1/apagar
resposta "a bia tenta apagar mesmo assim" 403
como bia POST /recados/99/apagar
resposta "apagar um que nao existe" 404
pede POST /recados/1/apagar
resposta "apagar sem login" 303
como ana POST /recados/1/apagar -H 'Sec-Fetch-Site: cross-site'
resposta "um formulario de outro site" 403
como ana POST /recados -d "texto=$(head -c 11000 /dev/zero | tr '\0' a)"
resposta "um corpo grande demais" 413
como ana2 POST /entrar -d 'nome=ana&senha=cavalo+na+chuva'
resposta "a ana entra em outro navegador" 303
como ana POST /senha -d 'atual=errada&nova=uma+senha+nova'
resposta "trocar a senha com a atual errada" 422
como ana POST /senha -d 'atual=cavalo+na+chuva&nova=uma+senha+nova'
resposta "trocar a senha" 303
como ana GET /
resposta "a sessao que trocou a senha continua" 200 'name="texto"'
como ana2 GET /
verifica "a outra sessao foi encerrada" sem 'name="texto"'
pede POST /entrar -d 'nome=ana&senha=cavalo+na+chuva'
resposta "a senha antiga nao vale mais" 422 "nome ou senha errados"
para
verifica "encerra com SIGTERM e codigo 0" test "$CODIGO" = 0
espera "promove a bia" "bia agora administra o mural" -banco "$b" -admin bia
espera_erro "promove quem nao existe" 1 '^Erro: ' -banco "$b" -admin ninguem
verifica "as senhas nao estao no banco" bash -c '! cat "$1"* | grep -aq "uma senha nova"' _ "$b"
sobe -porta "$PORTA" -banco "$b"
como ana GET /
resposta "a sessao continua depois de reiniciar" 200 'name="texto"'
como bia POST /recados/1/apagar
resposta "a administradora apaga o recado da ana" 303
como ana POST /sair
resposta "sair" 303
como ana GET /
verifica "depois de sair, nao ha formulario" sem 'name="texto"'
for i in 1 2 3 4 5; do pede POST /entrar -d 'nome=ana&senha=errada'; done
resposta "a quinta senha errada" 422
pede POST /entrar -d 'nome=ana&senha=uma+senha+nova'
resposta "depois de 5 erros, tem que esperar" 429
verifica "ha um Retry-After" cabecalho '^retry-after: [0-9]'
pede POST /entrar -d 'nome=bia&senha=barco+no+telhado'
resposta "a bia entra normalmente" 303
