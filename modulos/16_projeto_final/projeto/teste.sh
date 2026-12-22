etapa() { printf '\nEtapa %s\n' "$1"; }
dependencias

etapa "1: as regras"
if ! go test ./livro >"$TMP/etapa1" 2>&1; then
    falha "os testes do pacote livro nao passam:"
    grep -v '^FAIL\|^exit\|^---' "$TMP/etapa1" | head -n 25 | indenta
    exit 1
fi
ok "o pacote livro passou nos testes"

etapa "2: o banco e o terminal"
compila
unset "${!FINANCAS_@}"
espera_erro "sem FINANCAS_BANCO" 1 '^Erro: (.*[^A-Z_])?FINANCAS_BANCO' relatorio ana 2026-03
b=$TMP/f.db
export FINANCAS_BANCO=$b
senha() { SAIDA=$("$TMP/programa" conta "$1" <<<"$2" 2>&1); CODIGO=$?; }
senha ana 'cavalo na chuva'
verifica "cria a conta ana" test "$CODIGO" = 0
senha bia 'barco no telhado'
verifica "cria a conta bia" test "$CODIGO" = 0
senha ana 'outra senha boa'
verifica "recusa um nome em uso" test "$CODIGO" = 1
senha leo curta
verifica "recusa uma senha curta" test "$CODIGO" = 1
cat >"$TMP/a.csv" <<'FIM'
data;descricao;categoria;valor
2026-03-05;aluguel;Casa;-1.000,00
2026-03-06;"feira; frutas";mercado;-34,56
2026-03-07;café;lazer;-7
2026-03-07;café;lazer;-7,00
2026-03-01;salário;salário;3.000,00
2026-03-31;mercado grande;mercado;-200,00
2026-04-01;aluguel;casa;-1000
FIM
espera "importa 7 lancamentos" "novos: 7, repetidos: 0" importar ana "$TMP/a.csv"
espera "importa de novo o mesmo arquivo" "novos: 0, repetidos: 7" importar ana "$TMP/a.csv"
{ printf '\xef\xbb\xbf'; sed 's/$/\r/' "$TMP/a.csv"; printf '2026-03-07;café;lazer;-7,00\r\n'; } >"$TMP/w.csv"
espera "um arquivo do Windows, com mais um cafe" "novos: 1, repetidos: 7" importar ana "$TMP/w.csv"
{ sed 's/2026-03/2026-05/' "$TMP/a.csv"; echo '2026-05-40;x;y;-1'; } >"$TMP/r.csv"
espera_erro "um arquivo com a linha 9 errada" 1 '^Erro: .*linha 9' importar ana "$TMP/r.csv"
espera "nada dele foi gravado" $'ana, 2026-05\nreceitas: R$ 0,00\ndespesas: R$ 0,00\nsaldo: R$ 0,00' relatorio ana 2026-05
printf 'data;valor\n' >"$TMP/c.csv"
espera_erro "um arquivo com o cabecalho errado" 1 '^Erro: ' importar ana "$TMP/c.csv"
espera_erro "importar para quem nao existe" 1 '^Erro: ' importar leo "$TMP/a.csv"
roda limite ana Mercado 200,00
roda limite ana casa 1.200
roda limite ana viagem 5
roda limite ana viagem 0
espera "o relatorio de marco" $'ana, 2026-03\nreceitas: R$ 3.000,00\ndespesas: R$ 1.255,56\nsaldo: R$ 1.744,44\ncasa: R$ 1.000,00 de R$ 1.200,00\nmercado: R$ 234,56 de R$ 200,00 (passou)\nlazer: R$ 21,00' relatorio ana 2026-03
espera "a bia nao ve nada da ana" $'bia, 2026-03\nreceitas: R$ 0,00\ndespesas: R$ 0,00\nsaldo: R$ 0,00' relatorio bia 2026-03
espera_erro "um mes invalido" 1 '^Erro: ' relatorio ana 2026-13
espera_erro "um limite invalido" 1 '^Erro: ' limite ana casa muito
"$TMP/programa" exportar ana 2026-03 >"$TMP/e.csv" 2>&1
verifica "exportar mostra o cabecalho e 7 lancamentos" test "$(head -n 1 "$TMP/e.csv"):$(wc -l <"$TMP/e.csv")" = "data;descricao;categoria;valor:8"
espera "a bia importa o que a ana exportou" "novos: 7, repetidos: 0" importar bia "$TMP/e.csv"
espera "e a ana, o que ela mesma exportou" "novos: 0, repetidos: 7" importar ana "$TMP/e.csv"
awk 'BEGIN { print "data;descricao;categoria;valor"; for (i = 0; i < 20000; i++) printf "20%02d-%02d-%02d;compra %d;c%d;-%d,%02d\n", i % 20, i % 12 + 1, i % 28 + 1, i, i % 9, i % 300 + 1, i % 100 }' >"$TMP/g.csv"
senha leo 'pedra no caminho'
verifica "importa 20 mil linhas em menos de 10 segundos" timeout 10 "$TMP/programa" importar leo "$TMP/g.csv"
verifica "as senhas nao estao no banco" bash -c '! cat "$1"* | grep -aq "cavalo na chuva"' _ "$b"
if (($FALHAS > 0)); then exit 1; fi

etapa "3: as paginas"
porta_livre
export FINANCAS_ENDERECO=localhost:$PORTA
sobe
como() { local quem=$1; shift; pede "$@" -b "$TMP/$quem" -c "$TMP/$quem"; }
cabecalho() { grep -Eiq "$1" "$TMP/cabecalhos"; }
sem() { ! grep -Fq -- "$1" <<<"$SAIDA"; }
pede GET /
resposta "a pagina inicial, sem login" 303
verifica "vai para /entrar" cabecalho '^location: /entrar'
pede GET /entrar
resposta "GET /entrar" 200 'name="senha"'
verifica "ha uma Content-Security-Policy e um nosniff" bash -c 'grep -iq "^content-security-policy:.*default-src" "$1" && grep -iq "^x-content-type-options: nosniff" "$1"' _ "$TMP/cabecalhos"
pede POST /entrar -d 'nome=ana&senha=errada'
resposta "entrar com a senha errada" 422 "nome ou senha errados"
como ana POST /entrar -d 'nome=ana&senha=cavalo+na+chuva'
resposta "a ana, criada no terminal, entra" 303
verifica "o cookie tem HttpOnly e SameSite" cabecalho '^set-cookie:.*httponly.*samesite=lax'
como caio POST /cadastro -d 'nome=caio&senha=vento+no+quintal'
resposta "o caio se cadastra" 303
como ana GET '/?mes=2026-03'
resposta "o mes de marco da ana" 200 'R$ 3.000,00' 'R$ 1.255,56' 'R$ 1.744,44' 'feira; frutas' '<progress' 'mes=2026-02' 'mes=2026-04'
verifica "nao mostra outros meses" sem '2026-04-01'
verifica "do mais novo para o mais antigo" bash -c '[[ $1 == *"mercado grande"*aluguel*"sal"*  ]]' _ "$SAIDA"
como ana GET '/?mes=2026-3'
resposta "um mes invalido" 404
como ana GET /
resposta "sem ?mes, o mes atual" 200 "mes=$(date -d "$(date +%Y-%m-15) -1 month" +%Y-%m)"
como ana POST /lancamentos -d 'data=2026-06-10&categoria=Lazer&valor=1.050,00&tipo=despesa' --data-urlencode 'descricao=<b>show</b>'
resposta "um lancamento novo" 303
verifica "vai para o mes da data" cabecalho '^location: .*mes=2026-06'
como ana GET '/?mes=2026-06'
resposta "o lancamento aparece, sem virar HTML" 200 '&lt;b&gt;show' 'R$ 1.050,00'
id=$(grep -oE '/lancamentos/[0-9]+/apagar' <<<"$SAIDA" | head -n 1)
como ana POST /lancamentos -d 'data=2026-06-40&descricao=preenchida&categoria=&valor=-5&tipo=despesa'
resposta "um lancamento com erros" 422 'value="preenchida"'
como ana POST /lancamentos -d 'data=2026-06-10&descricao=x&categoria=y&valor=5&tipo=outro'
resposta "um tipo desconhecido" 422
como caio POST "$id"
resposta "o caio tenta apagar um da ana" 404
como caio GET '/?mes=2026-06'
verifica "o caio nao ve nada da ana" sem show
como ana POST "$id" -H 'Sec-Fetch-Site: cross-site'
resposta "um formulario de outro site" 403
como ana POST "$id"
resposta "a ana apaga" 303
como ana GET '/?mes=2026-06'
verifica "e ele some" sem show
como ana POST /limites -d 'categoria=lazer&valor=10'
resposta "um limite novo" 303
como ana POST /limites -d 'categoria=lazer&valor=x'
resposta "um limite invalido" 422
como ana GET '/exportar?mes=2026-03'
resposta "exportar" 200 "data;descricao;categoria;valor"
verifica "e um arquivo para baixar" cabecalho '^content-disposition: attachment'
como ana POST /lancamentos -d "descricao=$(head -c 11000 /dev/zero | tr '\0' a)"
resposta "um corpo grande demais" 413
como ana2 POST /entrar -d 'nome=ana&senha=cavalo+na+chuva'
como ana POST /conta -d 'atual=errada&nova=uma+senha+nova'
resposta "trocar a senha com a atual errada" 422
como ana POST /conta -d 'atual=cavalo+na+chuva&nova=uma+senha+nova'
resposta "trocar a senha" 303
como ana2 GET '/?mes=2026-03'
resposta "a outra sessao foi encerrada" 303
for i in 1 2 3 4 5; do pede POST /entrar -d 'nome=caio&senha=errada'; done
pede POST /entrar -d 'nome=caio&senha=vento+no+quintal'
resposta "depois de 5 senhas erradas" 429
if (($FALHAS > 0)); then exit 1; fi

etapa "4: a API"
como ana POST /tokens
token=$(grep -oE 'fin_[A-Z2-7]{26}' <<<"$SAIDA" | head -n 1)
verifica "POST /tokens mostra um token" test -n "$token"
verifica "o banco nao tem o token" bash -c '! cat "$1"* | grep -aq "$2"' _ "$b" "${token:-x}"
api() { pede "$@" -H "Authorization: Bearer $token"; }
pede GET '/api/resumo?mes=2026-03'
resposta "sem token" 401 '"erro":'
como ana GET '/api/resumo?mes=2026-03'
resposta "so com o cookie" 401
pede GET '/?mes=2026-03' -H "Authorization: Bearer $token"
resposta "o token nao vale nas paginas" 303
api GET '/api/resumo?mes=2026-03'
resposta "o resumo" 200
verifica "o resumo esta certo" test "$SAIDA" = '{"receitas":300000,"despesas":125556,"saldo":174444,"gastos":[{"categoria":"casa","centavos":100000,"limite":120000},{"categoria":"mercado","centavos":23456,"limite":20000},{"categoria":"lazer","centavos":2100,"limite":1000}]}'
api POST /api/lancamentos -d '{"data":"2026-07-01","descricao":"livro","categoria":"Estudo","centavos":-8990}'
resposta "criar" 201 '"data":"2026-07-01","descricao":"livro","categoria":"estudo","centavos":-8990}'
id=$(grep -oE '"id":[0-9]+' <<<"$SAIDA" | grep -oE '[0-9]+')
api GET '/api/lancamentos?mes=2026-07'
verifica "a lista esta certa" test "$SAIDA" = "{\"itens\":[{\"id\":$id,\"data\":\"2026-07-01\",\"descricao\":\"livro\",\"categoria\":\"estudo\",\"centavos\":-8990}]}"
api GET '/api/lancamentos?mes=2026-08'
verifica "uma lista vazia e []" test "$SAIDA" = '{"itens":[]}'
api GET '/api/lancamentos?mes=x'
resposta "um mes invalido" 422 '"erro":'
api POST /api/lancamentos -d '{"data":"2026-07-01"}'
resposta "faltam campos" 422 '"erro":'
api POST /api/lancamentos -d '{"data":"2026-07-01","descricao":"a","categoria":"b","centavos":1,"dono":2}'
resposta "um campo desconhecido" 400 '"erro":'
api POST /api/lancamentos -d '{'
resposta "JSON errado" 400 '"erro":'
api POST /api/lancamentos -d "{\"descricao\":\"$(head -c 11000 /dev/zero | tr '\0' a)\"}"
resposta "um corpo grande demais" 413 '"erro":'
dela=$token
como dora POST /cadastro -d 'nome=dora&senha=nuvem+de+algodao'
como dora POST /tokens
token=$(grep -oE 'fin_[A-Z2-7]{26}' <<<"$SAIDA" | head -n 1)
api DELETE "/api/lancamentos/$id"
resposta "a dora tenta apagar um da ana" 404
token=$dela
api DELETE "/api/lancamentos/$id"
resposta "a ana apaga" 204
como ana POST /tokens/apagar
resposta "apagar os tokens" 303
api GET '/api/resumo?mes=2026-03'
resposta "o token apagado nao vale mais" 401
para
verifica "encerra com SIGTERM e codigo 0" test "$CODIGO" = 0
if (($FALHAS > 0)); then exit 1; fi

etapa "5: a entrega"
testes_do_aluno 45
for p in livro banco web; do cobertura 65 "./$p"; done
vet
verifica "o codigo esta formatado" test -z "$(gofmt -l .)"
if [[ ! -f construir.sh ]]; then
    falha "o arquivo construir.sh nao existe"
    exit 1
fi
mkdir "$TMP/c"
for a in *; do [[ $a == dist ]] || cp -r "$a" "$TMP/c"; done
(unset "${!FINANCAS_@}"; cd "$TMP/c" && bash construir.sh 2.0.1) >"$TMP/construir.txt" 2>&1
verifica "construir.sh 2.0.1 funciona" test $? = 0
d=$TMP/c/dist
verifica "ha executaveis para amd64 e arm64, e as somas conferem" bash -c 'cd "$1" && test -s financas-2.0.1-linux-amd64 -a -s financas-2.0.1-linux-arm64 && sha256sum -c SHA256SUMS' _ "$d"
if ! cp "$d/financas-2.0.1-linux-$(go env GOARCH)" "$TMP/programa" 2>/dev/null; then
    head -n 15 "$TMP/construir.txt" | indenta
    exit 1
fi
roda versao
verifica "versao mostra 2.0.1" grep -q '2\.0\.1' <<<"$SAIDA"
FINANCAS_ESPERA=x espera_erro "com FINANCAS_ESPERA errada" 1 'FINANCAS_ESPERA'
export FINANCAS_ESPERA=2s FINANCAS_COPIAS=$TMP/copias FINANCAS_COPIAS_CADA=1s FINANCAS_COPIAS_MANTER=2
sobe
pede GET /vivo
resposta "GET /vivo" 200
pede GET /pronto -H 'X-Request-ID: corretor-7'
resposta "GET /pronto" 200 '"banco":"ok"'
verifica "o pedido esta no registro, em JSON" bash -c 'grep "^{.*\"pedido\":\"corretor-7\".*}$" "$1" | grep -q "\"rota\":\"GET /pronto\""' _ "$TMP/servidor.txt"
como ana POST /entrar -d 'nome=ana&senha=uma+senha+nova'
como ana GET '/?mes=2026-03'
resposta "a ana continua com os seus dados" 200 'R$ 1.744,44'
verifica "as paginas aparecem com a rota no registro" grep -q '"rota":"GET /{$}"' "$TMP/servidor.txt"
verifica "o registro nao tem senhas" bash -c '! grep -Eq "senha.nova|cavalo" "$1"' _ "$TMP/servidor.txt"
roda copiar "$TMP/manual"
c=$(tail -n 1 <<<"$SAIDA" | grep -o '/.*')
verifica "copiar funciona com o servidor no ar" test "$CODIGO" = 0 -a -s "${c:-nada}"
sleep 1.5
verifica "ha copias feitas sozinhas, no maximo 2" bash -c 'n=$(ls "$1" | wc -l); ((n == 1 || n == 2))' _ "$TMP/copias"
kill -TERM "$SERVIDOR"
sleep 0.5
pede GET /pronto
resposta "encerrando, /pronto" 503
pede GET /entrar
resposta "encerrando, as paginas ainda funcionam" 200
for ((i = 0; i < 50; i++)); do kill -0 "$SERVIDOR" 2>/dev/null || break; sleep 0.1; done
wait "$SERVIDOR"
verifica "termina sozinho, com o codigo 0" test $? = 0
SERVIDOR=""
FINANCAS_BANCO=$c espera "a copia tem tudo" "$("$TMP/programa" relatorio ana 2026-03)" relatorio ana 2026-03
i=implantacao
arquivo_contem $i/financas.service '^ExecStart=/opt/financas/' "a unidade executa o programa"
arquivo_contem $i/financas.service '^(DynamicUser=(yes|true)|User=[a-z_]+)' "a unidade tem um usuario proprio"
arquivo_contem $i/financas.service '^StateDirectory=financas' "a unidade tem um lugar para os dados"
arquivo_contem $i/financas.service '^ProtectSystem=strict' "a unidade protege o sistema"
arquivo_contem $i/financas.env '^FINANCAS_BANCO="?/var/lib/financas/' "financas.env: o banco"
arquivo_contem $i/financas.env '^FINANCAS_HTTPS="?true' "financas.env: HTTPS"
arquivo_contem $i/Caddyfile 'reverse_proxy' "o Caddyfile manda os pedidos para o programa"
for p in 'construir\.sh' journalctl importar copiar '[Rr]ecuper' '[Vv]oltar'; do arquivo_contem leia.txt "$p" "leia.txt fala de ${p//[^a-z.]/}"; done
