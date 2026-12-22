compila
testa_go
caso "duas contas" $'5 + 3 * 2 =\n2 ^ 10 - 24 =\nfim' "Resultado: 16.00
Resultado: 1000.00
Contas feitas: 2
Ate logo!"
caso "erros nao param o programa" $'8 / 0 + 1 =\n8 ? 2 =\n1.5 + 1 =\nfim' "Erro: divisao por zero
Erro: operador invalido
Resultado: 2.50
Contas feitas: 1
Ate logo!"
caso "so um numero" $'7 =\nfim' "Resultado: 7.00
Contas feitas: 1
Ate logo!"
exige 'defer ' "usa defer"
proibe 'math\.Pow' "a potencia e calculada com um for"
proibe '^var ' "nao ha variaveis de pacote"
formatado
vet
verifica "o programa calc foi compilado" test -x calc
arquivo_contem leia.txt 'go build' "leia.txt explica como compilar"
arquivo_contem leia.txt '=' "leia.txt tem um exemplo de conta"
