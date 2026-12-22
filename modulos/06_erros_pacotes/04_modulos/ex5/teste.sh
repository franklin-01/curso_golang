arquivo_contem go.mod '^module exemplo\.com/financas$' "o modulo se chama exemplo.com/financas"
erros='linha 4: tipo invalido: "doacao"
linha 6: valor invalido: "abc"'
compila ./cmd/saldo
caso "saldo com dados.txt" "$(cat dados.txt)" "Receitas: 500000
Despesas: 187050
Saldo: 312950
$erros"
caso "saldo negativo e formato invalido" $'despesa;x;10\noi\ndespesa;x;-1' 'Receitas: 0
Despesas: 10
Saldo: -10
linha 2: formato invalido
linha 3: valor invalido: "-1"'
compila ./cmd/categorias
caso "categorias com dados.txt" "$(cat dados.txt)" "aluguel          120000  64%
mercado           67050  36%
$erros"
caso "empate em ordem alfabetica" $'despesa;b;50\ndespesa;a;50' "a                    50  50%
b                    50  50%"
verifica "ha pacotes em internal/lancamento e internal/resumo" test -d internal/lancamento -a -d internal/resumo
verifica "a logica de leitura esta em um lugar so" bash -c '! grep -rqE "strconv|strings\.Split" cmd'
verifica "o codigo esta formatado" test -z "$(gofmt -l .)"
vet
