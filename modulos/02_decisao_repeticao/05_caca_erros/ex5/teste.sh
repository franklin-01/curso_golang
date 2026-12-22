compila
caso "exemplo do enunciado" $'50\n3\n25.5\n0\n10\n5\n0' 'Item ignorado
Itens: 8
Total: R$ 180.00
Media por item: R$ 22.50'
caso "desconto de 20%" $'250\n2\n0' 'Itens: 2
Total: R$ 400.00
Media por item: R$ 200.00'
caso "sem desconto" $'9.9\n1\n0' 'Itens: 1
Total: R$ 9.90
Media por item: R$ 9.90'
caso "nenhum item" 0 "Nenhum item"
caso "so itens ignorados" $'5\n-1\n0' "Item ignorado
Nenhum item"
vet
