compila
exata 'Moqueca: R$ 45.90
Feijoada: R$ 38.00
Disponiveis: 2 de 3'
pasta_limpa
caso "sem o arquivo" "" "Erro: open cardapio.json: no such file or directory"
echo '[{"nome":"Cha","preco":5,"disponivel":true}]' >cardapio.json
exata 'Cha: R$ 5.00
Disponiveis: 1 de 1'
echo '[{"nome":' >cardapio.json
executa "" && verifica "avisa quando o JSON esta errado" grep -q '^Erro: ' <<<"$SAIDA"
