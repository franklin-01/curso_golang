compila
caso "peso 70, altura 1.75" $'70\n1.75' "IMC: 22.86
Dentro da faixa: true"
caso "peso 50, altura 1.80" $'50\n1.80' "IMC: 15.43
Dentro da faixa: false"
caso "inicio da faixa (18.5)" $'74\n2' "IMC: 18.50
Dentro da faixa: true"
caso "fim da faixa (25)" $'100\n2' "IMC: 25.00
Dentro da faixa: false"
for parte in entrada processamento 'sa(i|í)da'; do
    verifica "ha um comentario para a parte: ${parte/(i|í)/i}" grep -Eiq "//.*$parte" main.go
done
formatado
verifica "o programa imc foi compilado" test -x imc
arquivo_contem leia.txt 'go build' "leia.txt explica como compilar"
arquivo_contem leia.txt '\./imc' "leia.txt explica como executar"
