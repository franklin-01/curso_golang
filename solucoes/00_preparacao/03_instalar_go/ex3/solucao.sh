cp modelo.txt ficha.txt
# No editor voce digita os valores que os comandos mostraram. Aqui,
# $(comando) coloca o resultado do comando dentro do texto.
echo "SISTEMA=$(go env GOOS)" > ficha.txt
echo "PROCESSADOR=$(uname -m)" >> ficha.txt
echo "PASTA_DO_GO=$(go env GOROOT)" >> ficha.txt
