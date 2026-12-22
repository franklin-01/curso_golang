arquivo_contem go.mod '^module exemplo\.com/recados$' "o modulo se chama exemplo.com/recados"
compila
testa_go ./...
proibe 'armazem\.(Memoria|JSON|Texto|Nov[ao])' "a main so conhece a interface"
verifica "o codigo esta formatado" test -z "$(gofmt -l .)"
vet
arquivo_contem leia.txt 'armazem' "leia.txt explica como acrescentar um armazem"
usa() { printf '%s\n' "$1" | timeout 5 "$TMP/programa" "${@:2}" 2>"$TMP/stderr" | limpa; }
pasta_limpa
verifica "memoria" test "$(usa $'guardar pao comprar na volta\nguardar b x\npegar pao\nlistar\napagar b\npegar b\nvoar\nlistar')" = \
    $'comprar na volta\nb\npao\nErro: b: chave nao existe\nErro: comando invalido\npao'
for tipo in json texto; do
    usa $'guardar um a = "b"\nguardar dois 2' -tipo $tipo -arquivo $tipo.dat >/dev/null
    verifica "$tipo guarda entre execucoes" test "$(usa $'pegar um\nlistar' -tipo $tipo -arquivo $tipo.dat)" = $'a = "b"\ndois\num'
done
verifica "o formato do tipo texto" test "$(cat texto.dat)" = $'"dois"="2"\n"um"="a = \\"b\\""'
usa $'guardar x 1\npegar y' -registro >/dev/null
verifica "-registro escreve no stderr" test "$(cat "$TMP/stderr")" = $'guardar x: ok\npegar y: y: chave nao existe'
espera_erro "tipo desconhecido" 2 '^Erro: tipo desconhecido: "xml"$' -tipo xml -arquivo x
espera_erro "sem o arquivo" 2 '^Erro: falta a opcao -arquivo$' -tipo json
echo '{' >ruim
espera_erro "arquivo corrompido" 1 '^Erro: ' -tipo json -arquivo ruim
verifica "nao grava por cima do arquivo corrompido" test "$(cat ruim)" = '{'
