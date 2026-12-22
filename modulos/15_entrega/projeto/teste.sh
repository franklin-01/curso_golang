dependencias
testes_do_aluno 25
for p in web banco; do cobertura 60 "./$p"; done
vet
verifica "o codigo esta formatado" test -z "$(gofmt -l .)"
if [[ ! -f construir.sh ]]; then
    falha "o arquivo construir.sh nao existe"
    exit 1
fi
mkdir "$TMP/c"
for a in *; do [[ $a == dist ]] || cp -r "$a" "$TMP/c"; done
(cd "$TMP/c" && bash construir.sh 9.8.7) >"$TMP/construir.txt" 2>&1
verifica "construir.sh 9.8.7 funciona" test $? = 0
d=$TMP/c/dist
verifica "ha executaveis para amd64 e arm64" test -s "$d/mural-9.8.7-linux-amd64" -a -s "$d/mural-9.8.7-linux-arm64"
verifica "as somas conferem" bash -c 'cd "$1" && sha256sum -c SHA256SUMS' _ "$d"
if ! cp "$d/mural-9.8.7-linux-$(go env GOARCH)" "$TMP/programa" 2>/dev/null; then
    head -n 15 "$TMP/construir.txt" | indenta
    exit 1
fi
go version -m "$TMP/programa" >"$TMP/m"
verifica "feito com CGO_ENABLED=0 e -trimpath" bash -c 'grep -q CGO_ENABLED=0 "$1" && grep -q trimpath=true "$1"' _ "$TMP/m"
porta_livre
b=$TMP/m.db
unset "${!MURAL_@}"
espera_erro "sem MURAL_BANCO" 1 '^Erro: (.*[^A-Z_])?MURAL_BANCO'
export MURAL_BANCO=$b MURAL_ENDERECO=localhost:$PORTA MURAL_PROXY=true MURAL_COPIAS=$TMP/copias MURAL_COPIAS_CADA=1s MURAL_COPIAS_MANTER=2
MURAL_NIVEL=alto espera_erro "com MURAL_NIVEL errada" 1 'MURAL_NIVEL'
MURAL_COPIAS_CADA=x espera_erro "com MURAL_COPIAS_CADA errada" 1 'MURAL_COPIAS_CADA'
espera_erro "um comando desconhecido" 1 '^Erro: ' dancar
roda versao
verifica "versao mostra 9.8.7" grep -q '9\.8\.7' <<<"$SAIDA"
sobe
como() { local quem=$1; shift; pede "$@" -b "$TMP/$quem" -c "$TMP/$quem"; }
pede GET /vivo
resposta "GET /vivo" 200
pede GET /pronto
resposta "GET /pronto" 200 '"banco":"ok"' '"pronto":true'
como ana POST /cadastro -d 'nome=ana&senha=cavalo+na+chuva'
resposta "cadastro da ana" 303
como ana POST /recados -d texto=ola-do-corretor -H 'X-Request-ID: corretor-42'
resposta "a ana deixa um recado" 303
verifica "o codigo do pedido volta na resposta" grep -iq '^x-request-id: corretor-42' "$TMP/cabecalhos"
como ana GET '/?busca=segredinho'
s=$TMP/servidor.txt
verifica "o pedido esta no registro, em JSON" bash -c 'grep "\"pedido\":\"corretor-42\"" "$1" | grep "^{.*}$" | grep "\"rota\":\"POST /recados\"" | grep "\"metodo\":\"POST\"" | grep -q "\"status\":303"' _ "$s"
verifica "o registro nao tem senhas, sessoes nem a busca" bash -c '! grep -Eq "cavalo|segredinho|$(awk "/sessao/{print \$NF}" "$2")" "$1"' _ "$s" "$TMP/ana"
for i in 1 2 3 4 5; do pede POST /entrar -d 'nome=ana&senha=errada' -H "X-Forwarded-For: 9.9.9.$i, 10.0.0.1"; done
pede POST /entrar -d 'nome=ana&senha=cavalo+na+chuva' -H 'X-Forwarded-For: 10.0.0.1'
resposta "depois de 5 erros do mesmo IP" 429
pede POST /entrar -d 'nome=ana&senha=cavalo+na+chuva' -H 'X-Forwarded-For: 10.0.0.1, 10.0.0.2'
resposta "a ana entra de outro IP" 303
roda copiar "$TMP/manual"
c=$(tail -n 1 <<<"$SAIDA" | grep -o '/.*')
verifica "copiar funciona com o servidor no ar" test "$CODIGO" = 0 -a -s "${c:-nada}"
sleep 3.5
n=$(ls "$TMP/copias" 2>/dev/null | wc -l)
verifica "ha copias feitas sozinhas, e so as 2 mais novas" test "$n" = 2
como ana POST /recados -d texto=depois-da-copia
espera "promove a ana com o servidor no ar" "ana agora administra o mural" admin ana
MURAL_BANCO=$TMP/outro.db espera_erro "promove quem nao existe" 1 '^Erro: ' admin ninguem
espera_erro "com a porta em uso" 1 '^Erro: '
para
verifica "encerra com SIGTERM e codigo 0" test "$CODIGO" = 0
export MURAL_BANCO=$c MURAL_PROXY=false MURAL_ESPERA=2s MURAL_COPIAS=
sobe
pede GET /
resposta "o banco recuperado da copia tem o recado" 200 ola-do-corretor
verifica "e nao tem o que veio depois dela" bash -c '! grep -q depois-da-copia <<<"$1"' _ "$SAIDA"
for i in 1 2 3 4 5; do pede POST /entrar -d 'nome=ana&senha=errada' -H "X-Forwarded-For: 10.0.0.$i"; done
pede POST /entrar -d 'nome=ana&senha=errada' -H 'X-Forwarded-For: 10.0.0.9'
resposta "sem MURAL_PROXY, o cabecalho e ignorado" 429
kill -TERM "$SERVIDOR"
sleep 0.5
pede GET /pronto
resposta "encerrando, /pronto" 503
pede GET /
resposta "encerrando, as paginas ainda funcionam" 200
for ((i = 0; i < 50; i++)); do kill -0 "$SERVIDOR" 2>/dev/null || break; sleep 0.1; done
wait "$SERVIDOR"
verifica "termina sozinho, com o codigo 0" test $? = 0
SERVIDOR=""
i=implantacao
arquivo_contem $i/mural.service '^ExecStart=/opt/mural/' "a unidade executa o mural"
arquivo_contem $i/mural.service '^EnvironmentFile=/' "a unidade le a configuracao"
arquivo_contem $i/mural.service '^(DynamicUser=(yes|true)|User=[a-z_]+)' "a unidade tem um usuario proprio"
arquivo_contem $i/mural.service '^StateDirectory=mural' "a unidade tem um lugar para os dados"
arquivo_contem $i/mural.service '^Restart=(on-failure|always)' "a unidade reinicia o programa"
arquivo_contem $i/mural.service '^ProtectSystem=strict' "a unidade protege o sistema"
arquivo_contem $i/mural.env '^MURAL_BANCO="?/var/lib/mural/' "mural.env: o banco"
arquivo_contem $i/mural.env '^MURAL_HTTPS="?true' "mural.env: HTTPS"
arquivo_contem $i/mural.env '^MURAL_PROXY="?true' "mural.env: ha um intermediario"
arquivo_contem $i/mural.env '^MURAL_COPIAS="?/' "mural.env: copias"
arquivo_contem $i/Caddyfile 'reverse_proxy' "o Caddyfile manda os pedidos para o mural"
for p in 'construir\.sh' journalctl systemctl copiar '[Rr]ecuper' '[Vv]oltar'; do arquivo_contem leia.txt "$p" "leia.txt fala de ${p//[^a-z.]/}"; done
