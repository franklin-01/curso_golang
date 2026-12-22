#!/usr/bin/env bash
# Corretor dos exercicios. O comando ./curso testar executa este arquivo
# dentro da pasta do exercicio. Cada teste.sh usa as funcoes abaixo.

set -u
export GOFLAGS="${GOFLAGS:-} -buildvcs=false"

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
FALHAS=0
SAIDA=""

ok() { echo "  [ok]    $1"; }

falha() {
    echo "  [falha] $1"
    FALHAS=$((FALHAS + 1))
}

# verifica "descricao" comando...   passa se o comando der certo
verifica() {
    local descricao=$1
    shift
    if "$@" >/dev/null 2>&1; then ok "$descricao"; else falha "$descricao"; fi
}

nao_existe() { [[ ! -e $1 ]]; }

# Remove espacos no fim das linhas.
limpa() { sed 's/[[:space:]]*$//'; }

indenta() { sed 's/^/          /'; }

# arquivo_contem arquivo "expressao" "descricao"
arquivo_contem() {
    if [[ ! -f $1 ]]; then
        falha "$3 (o arquivo $1 nao existe)"
    elif grep -Eiq -- "$2" "$1"; then
        ok "$3"
    else
        falha "$3"
    fi
}

# Codigo do aluno sem os comentarios.
codigo() { sed 's://.*$::' "${1:-main.go}" 2>/dev/null; }

# exige "expressao" "descricao" [arquivo]
exige() {
    if codigo "${3:-main.go}" | grep -Eq -- "$1"; then ok "$2"; else falha "$2"; fi
}

# proibe "expressao" "descricao" [arquivo]
proibe() {
    if codigo "${3:-main.go}" | grep -Eq -- "$1"; then falha "$2"; else ok "$2"; fi
}

# Prepara a opcao -race quando CORRIDA=1. Ela precisa de um compilador C.
CORRIDA=0
RACE=()
opcoes_corrida() {
    RACE=()
    [[ $CORRIDA -eq 1 ]] || return 0
    if command -v "$(go env CC)" >/dev/null; then
        RACE=(-race)
    elif [[ -z ${AVISOU:-} ]]; then
        AVISOU=1
        echo "  [aviso] sem o gcc, nao da para procurar corridas (instale o gcc)"
    fi
}

# compila [pasta]   interrompe a correcao se o programa nao compilar.
# Com CORRIDA=1 antes, o detector de corridas tambem e usado.
compila() {
    local pasta=${1:-.}
    if ! command -v go >/dev/null; then
        falha "o comando go nao foi encontrado (reveja a aula 00/03)"
        exit 1
    fi
    if [[ ! -f $pasta/main.go ]]; then
        falha "o arquivo $pasta/main.go nao existe"
        exit 1
    fi
    opcoes_corrida
    if ! go build ${RACE[@]+"${RACE[@]}"} -o "$TMP/programa" "$pasta" 2>"$TMP/erros"; then
        falha "o programa nao compila. Mensagens do Go:"
        indenta <"$TMP/erros"
        exit 1
    fi
    ok "o programa compila"
}

formatado() {
    if [[ -z $(gofmt -l "${1:-main.go}" 2>&1) ]]; then
        ok "o codigo esta formatado"
    else
        falha "o codigo nao esta formatado (use: gofmt -w ${1:-main.go})"
    fi
}

# Executa o programa com a entrada dada e guarda o resultado em SAIDA.
executa() {
    local codigo_saida
    SAIDA=$(printf '%s\n' "$1" | timeout 5 "$TMP/programa" 2>&1 | head -c 100000 | limpa
        exit "${PIPESTATUS[1]}")
    codigo_saida=$?
    # Um laco que mostra texto sem parar encheria a tela e a memoria.
    if ((${#SAIDA} > 90000)); then
        falha "o programa mostra texto sem parar (ha um laco que nao termina?)"
        SAIDA=""
        return 1
    fi
    if [[ $codigo_saida -eq 124 ]]; then
        falha "o programa demorou mais de 5 segundos e foi interrompido"
        return 1
    elif [[ $codigo_saida -ne 0 ]]; then
        falha "o programa terminou com erro:"
        echo "$SAIDA" | indenta
        return 1
    fi
}

mostra_diferenca() {
    echo "        Esperado:"
    echo "$1" | indenta
    echo "        Seu programa mostrou:"
    echo "${SAIDA:-(nada)}" | indenta
}

# exata "texto"   a saida precisa ser igual ao texto
exata() {
    local esperado
    esperado=$(echo "$1" | limpa)
    executa "" || return
    if [[ $SAIDA == "$esperado" ]]; then
        ok "a saida esta correta"
    else
        falha "a saida esta diferente"
        mostra_diferenca "$esperado"
    fi
}

# caso "descricao" "entrada" "linhas esperadas"
# As perguntas do programa sao livres: cada linha esperada precisa
# aparecer, na ordem, sozinha ou logo depois de uma pergunta.
caso() {
    local linha i=0
    local -a esperadas
    executa "$2" || return
    mapfile -t esperadas <<<"$3"
    while IFS= read -r linha; do
        ((i < ${#esperadas[@]})) || break
        case $linha in
        "${esperadas[i]}" | *[\ :\?\>]"${esperadas[i]}") i=$((i + 1)) ;;
        esac
    done <<<"$SAIDA"
    if ((i == ${#esperadas[@]})); then
        ok "$1"
    else
        falha "$1"
        echo "        Dados digitados: ${2//$'\n'/, }"
        mostra_diferenca "$3"
    fi
}

# testa_go [pacote]   executa os testes escritos em Go (arquivos _test.go)
testa_go() {
    opcoes_corrida
    if go test ${RACE[@]+"${RACE[@]}"} -count=1 -timeout 20s "${1:-.}" >"$TMP/testes" 2>&1; then
        ok "as funcoes passaram nos testes"
        return
    fi
    falha "as funcoes ainda nao passaram nos testes:"
    grep -Ev '^(FAIL|ok |exit status|=== |[[:space:]]*--- |#)' "$TMP/testes" |
        head -n 25 | indenta
}

# testes_do_aluno minimo   os testes escritos pelo aluno passam, e ha pelo
# menos esta quantidade (cada caso com t.Run tambem conta)
testes_do_aluno() {
    local n
    opcoes_corrida
    if ! go test ${RACE[@]+"${RACE[@]}"} -v -count=1 -timeout 20s ./... >"$TMP/testes" 2>&1; then
        falha "os seus testes nao passam com o seu codigo:"
        grep -Ev '^(FAIL|ok |exit status|=== |[[:space:]]*--- PASS|#)' "$TMP/testes" |
            head -n 25 | indenta
        return 1
    fi
    n=$(grep -Ec '^ *--- PASS' "$TMP/testes")
    if ((n < $1)); then
        falha "ha $n teste(s), e o exercicio pede pelo menos $1"
        return 1
    fi
    ok "os seus testes passam ($n)"
}

# Copia a pasta e troca o arquivo pela versao do corretor, alterada pela
# expressao do sed. O resultado dos testes do aluno fica em RESULTADO:
# passou, falhou ou quebrou (nao compila).
com_versao() {
    local arquivo=$1 expressao=$2 origem=$1 area
    [[ -f .referencia/$arquivo ]] && origem=.referencia/$arquivo
    area=$(mktemp -d -p "$TMP")
    cp -r ./. "$area/"
    sed -E "$expressao" "$origem" >"$area/$arquivo" 2>/dev/null
    if [[ -n $expressao ]] && cmp -s "$origem" "$area/$arquivo"; then
        RESULTADO=alterado
    elif (cd "$area" && go test -vet=off -count=1 -timeout 10s ./...) >"$TMP/testes" 2>&1; then
        RESULTADO=passou
    elif grep -Eq '\[(build|setup) failed\]' "$TMP/testes"; then
        RESULTADO=quebrou
    else
        RESULTADO=falhou
    fi
}

# codigo_certo   confere o codigo do aluno com os testes do corretor, que
# ficam em .referencia, no lugar dos testes do aluno
codigo_certo() {
    local area
    opcoes_corrida
    area=$(mktemp -d -p "$TMP")
    cp -r ./. "$area/"
    find "$area" -name '*_test.go' -not -path '*/.referencia/*' -exec rm -f {} +
    (cd "$area/.referencia" && find . -name '*_test.go' -exec cp --parents {} "$area/" \;)
    if (cd "$area" && go test ${RACE[@]+"${RACE[@]}"} -count=1 -timeout 20s ./...) >"$TMP/testes" 2>&1; then
        ok "o seu codigo segue o enunciado"
    else
        falha "o seu codigo ainda nao segue o enunciado:"
        grep -Ev '^(FAIL|ok |exit status|=== |[[:space:]]*--- |#)' "$TMP/testes" |
            head -n 20 | indenta
    fi
}

# referencia arquivo   os testes do aluno passam com o codigo certo
referencia() {
    com_versao "$1" ""
    case $RESULTADO in
    passou) ok "os seus testes aceitam uma solucao correta" ;;
    quebrou)
        falha "os seus testes nao compilam com outra solucao correta:"
        grep '_test.go:' "$TMP/testes" | head -n 5 | indenta
        ;;
    *)
        falha "os seus testes reprovam uma solucao correta (reveja o enunciado):"
        grep '_test.go:' "$TMP/testes" | head -n 5 | indenta
        ;;
    esac
}

# mutante "defeito" arquivo "expressao do sed"
# Os testes do aluno precisam falhar quando o codigo tem o defeito.
mutante() {
    com_versao "$2" "$3"
    case $RESULTADO in
    falhou) ok "os testes percebem o defeito: $1" ;;
    passou) falha "os testes nao percebem o defeito: $1" ;;
    alterado) falha "$2 foi alterado; desfaca as mudancas nesse arquivo" ;;
    quebrou) falha "os testes nao compilam com a versao do corretor: $1" ;;
    esac
}

# cobertura minimo [pacote]
cobertura() {
    local pacote=${2:-.} c
    c=$(go test -count=1 -timeout 20s -cover "$pacote" 2>/dev/null |
        sed -nE 's/.*coverage: ([0-9]+)(\.[0-9]+)?% .*/\1/p')
    if ((${c:-0} >= $1)); then
        ok "a cobertura e de $c% (minimo: $1%)"
    else
        falha "a cobertura e de ${c:-0}% (minimo: $1%)"
    fi
}

vet() { verifica "o go vet nao encontrou problemas" go vet ./...; }

# roda argumentos...   executa com argumentos: SAIDA, ERRO e CODIGO
roda() {
    SAIDA=$(timeout 5 "$TMP/programa" "$@" 2>"$TMP/stderr" </dev/null | limpa
        exit "${PIPESTATUS[0]}")
    CODIGO=$?
    ERRO=$(limpa <"$TMP/stderr")
}

# espera "descricao" "saida exata" argumentos...
espera() {
    local descricao=$1 esperado=$2
    shift 2
    roda "$@"
    if [[ $CODIGO -eq 0 && $SAIDA == "$esperado" ]]; then
        ok "$descricao"
    else
        falha "$descricao"
        echo "        Argumentos: $*"
        mostra_diferenca "$esperado"
        [[ -n $ERRO ]] && echo "        Mensagens de erro:" && echo "$ERRO" | indenta
        [[ $CODIGO -ne 0 ]] && echo "        Codigo de saida: $CODIGO (esperado: 0)"
    fi
}

# espera_erro "descricao" codigo "expressao" argumentos...
# O programa precisa sair com o codigo e avisar na saida de erros.
espera_erro() {
    local descricao=$1 codigo=$2 expressao=$3
    shift 3
    roda "$@"
    if [[ $CODIGO -eq $codigo ]] && grep -Eiq -- "$expressao" <<<"$ERRO"; then
        ok "$descricao"
    else
        falha "$descricao"
        echo "        Argumentos: $*"
        echo "        Codigo de saida: $CODIGO (esperado: $codigo)"
        echo "        Saida de erros (stderr):"
        echo "${ERRO:-(nada)}" | indenta
    fi
}

# ---------------------------------------------------- servidores web

SERVIDOR=""
trap '[[ -n $SERVIDOR ]] && kill -9 $SERVIDOR 2>/dev/null; rm -rf "$TMP"' EXIT

# Escolhe uma porta livre: PORTA e BASE.
porta_livre() {
    while PORTA=$((20000 + RANDOM % 30000)); do
        (exec 3<>"/dev/tcp/127.0.0.1/$PORTA") 2>/dev/null || break
    done
    BASE="http://localhost:$PORTA"
}

# sobe argumentos...   inicia o programa do aluno, que deve atender na
# PORTA, e espera ate ele responder. A saida fica em $TMP/servidor.txt.
sobe() {
    local i
    if ! command -v curl >/dev/null; then
        falha "o comando curl nao foi encontrado (instale o curl)"
        exit 1
    fi
    "$TMP/programa" "$@" >"$TMP/servidor.txt" 2>&1 </dev/null &
    SERVIDOR=$!
    for ((i = 0; i < 60; i++)); do
        kill -0 "$SERVIDOR" 2>/dev/null || break
        if (exec 3<>"/dev/tcp/localhost/$PORTA") 2>/dev/null; then
            ok "o servidor esta no ar"
            return
        fi
        sleep 0.1
    done
    falha "o servidor nao atendeu na porta $PORTA. Ele mostrou:"
    head -n 15 "$TMP/servidor.txt" | indenta
    exit 1
}

# pede metodo caminho [opcoes do curl]   guarda STATUS, SAIDA (o corpo) e
# os cabecalhos, em $TMP/cabecalhos
pede() {
    local metodo=$1 caminho=$2
    shift 2
    [[ $metodo == HEAD ]] && set -- -I "$@"
    STATUS=$(curl -s -m 5 -X "$metodo" -D "$TMP/cabecalhos" -o "$TMP/corpo" \
        -w '%{http_code}' --path-as-is "$@" "$BASE$caminho")
    SAIDA=$(cat "$TMP/corpo" 2>/dev/null)
}

# resposta "descricao" status ["texto no corpo"]...   confere o ultimo pede
resposta() {
    local descricao=$1 status=$2 texto
    shift 2
    if [[ $STATUS != "$status" ]]; then
        falha "$descricao: o status foi $STATUS (esperado: $status)"
        head -n 8 <<<"$SAIDA" | indenta
        return
    fi
    for texto in "$@"; do
        if [[ $SAIDA != *"$texto"* ]]; then
            falha "$descricao: falta \"$texto\" na resposta:"
            head -n 15 <<<"$SAIDA" | indenta
            return
        fi
    done
    ok "$descricao"
}

# para [sinal]   manda o sinal (TERM) e guarda o CODIGO de saida
para() {
    local i
    kill -"${1:-TERM}" "$SERVIDOR" 2>/dev/null
    for ((i = 0; i < 100; i++)); do
        kill -0 "$SERVIDOR" 2>/dev/null || break
        sleep 0.1
    done
    if kill -9 "$SERVIDOR" 2>/dev/null; then
        wait "$SERVIDOR" 2>/dev/null
        CODIGO=parado
    else
        wait "$SERVIDOR" 2>/dev/null
        CODIGO=$?
    fi
    SERVIDOR=""
}

# ---------------------------------------------------- bancos de dados

# dependencias   baixa os pacotes do go.mod e compila o SQLite, avisando
# que a primeira vez demora
dependencias() {
    local i
    if ! go mod download >"$TMP/erros" 2>&1; then
        falha "nao foi possivel baixar os pacotes (ha internet?). O Go disse:"
        tail -n 5 "$TMP/erros" | indenta
        exit 1
    fi
    go build modernc.org/sqlite >/dev/null 2>&1 &
    for ((i = 0; i < 30; i++)); do
        kill -0 $! 2>/dev/null || return 0
        sleep 0.1
    done
    echo "  Compilando o SQLite. So na primeira vez, isso demora um pouco..."
    wait $!
}

# lite banco   executa os comandos da entrada, parando no primeiro erro
lite() {
    { printf "PRAGMA foreign_keys = ON; "; cat; } |
        sqlite3 -batch -bail -init /dev/null "$1" 2>&1
}

# banco arquivo.sql...   cria $TMP/banco.db com os arquivos, na ordem
banco() {
    local f
    if ! command -v sqlite3 >/dev/null; then
        falha "o comando sqlite3 nao foi encontrado (veja a aula 12/01)"
        exit 1
    fi
    rm -f "$TMP/banco.db"
    for f in "$@"; do
        if [[ ! -f $f ]]; then
            falha "o arquivo $f nao existe"
            exit 1
        fi
        if ! lite "$TMP/banco.db" <"$f" >"$TMP/erros"; then
            falha "o SQLite recusou o arquivo $f:"
            head -n 5 "$TMP/erros" | indenta
            exit 1
        fi
    done
}

# consulta "descricao" "linhas esperadas" "comandos"|arquivo.sql
# Executa em uma copia do banco.
consulta() {
    if [[ $3 == *.sql && ! -f $3 ]]; then
        falha "$1: o arquivo $3 nao existe"
        return
    fi
    cp "$TMP/banco.db" "$TMP/copia.db"
    if [[ $3 == *.sql ]]; then
        SAIDA=$(lite "$TMP/copia.db" <"$3" | limpa)
    else
        SAIDA=$(lite "$TMP/copia.db" <<<"$3" | limpa)
    fi
    if [[ $SAIDA == "$2" ]]; then
        ok "$1"
    else
        falha "$1"
        echo "        Esperado:"
        echo "$2" | indenta
        echo "        Resultado:"
        echo "${SAIDA:-(nada)}" | head -n 15 | indenta
    fi
}

# recusa "descricao" "comandos"   o banco precisa recusar o ultimo comando
recusa() {
    cp "$TMP/banco.db" "$TMP/copia.db"
    if lite "$TMP/copia.db" <<<"$2" >"$TMP/erros"; then
        falha "$1: o banco aceitou $2"
    elif grep -q 'constraint failed' "$TMP/erros"; then
        ok "$1"
    else
        falha "$1: o erro foi outro:"
        head -n 3 "$TMP/erros" | indenta
    fi
}

# Pasta vazia para os exercicios que criam arquivos.
pasta_limpa() { mkdir -p "$TMP/area" && cd "$TMP/area" || exit 1; }

if [[ -f teste.sh ]]; then
    # shellcheck disable=SC1091
    source ./teste.sh
elif compgen -G '*_test.go' >/dev/null; then
    go test . || FALHAS=1
else
    falha "este exercicio nao tem testes"
fi

[[ $FALHAS -eq 0 ]]
