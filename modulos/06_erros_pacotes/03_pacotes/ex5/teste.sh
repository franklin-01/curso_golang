compila
testa_go ./...
caso "exemplo do enunciado" $'suco 2\npizza 1\nbolo 1\nsuco 1' 'Erro: pizza: produto desconhecido
3 x suco = R$ 21,00
1 x bolo = R$ 9,25
Total: R$ 30,25
Temos: bolo, cafe, suco'
caso "quantidade invalida" $'cafe 0\ncafe 1' 'Erro: quantidade invalida
1 x cafe = R$ 4,50
Total: R$ 4,50'
executa "cafe 1" && verifica "o cardapio so aparece quando precisa" test "$(grep -c Temos <<<"$SAIDA")" -eq 0
vet
verifica "o codigo esta formatado" test -z "$(gofmt -l .)"
