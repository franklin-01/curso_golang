compila
testa_go ./...
verifica "o pacote deposito nao mostra nada na tela" bash -c '! grep -rq "fmt\.Print" deposito'
vet
pasta_limpa
caso "primeira execucao" $'listar\nentrar cafe 10\nentrar arroz 5\nsair cafe 3\nsair cafe 8\nsair cha 1\nentrar cafe x\nentrar cafe 0\nvoar' 'Estoque vazio
cafe: 10
arroz: 5
cafe: 7
Erro: so ha 7 de cafe
Erro: produto desconhecido: cha
Erro: quantidade invalida: "x"
Erro: quantidade invalida: "0"
Erro: comando invalido'
caso "segunda execucao continua de onde parou" $'listar\nsair arroz 5\nlistar' "arroz: 5
cafe: 7
arroz: 0
cafe: 7"
executa "listar" && verifica "o produto zerado foi removido" test "$SAIDA" = "cafe: 7"
echo '{"cafe": 7' >estoque.json
executa "entrar cafe 1" && verifica "avisa que o arquivo esta corrompido" grep -q '^Erro: ler estoque.json: ' <<<"$SAIDA"
verifica "nao grava por cima do arquivo corrompido" test "$(cat estoque.json)" = '{"cafe": 7'
