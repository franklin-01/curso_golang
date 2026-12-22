compila
caso "3 canetas de 2.5" $'caneta\n3\n2.5' '3 x caneta
Subtotal: R$ 7.50
Entrega: R$ 5.90
Total: R$ 13.40
Compra acima de R$ 50: false'
caso "2 mochilas de 80" $'mochila\n2\n80' '2 x mochila
Subtotal: R$ 160.00
Entrega: R$ 5.90
Total: R$ 165.90
Compra acima de R$ 50: true'
caso "subtotal de exatamente 50" $'livro\n1\n50' '1 x livro
Subtotal: R$ 50.00
Entrega: R$ 5.90
Total: R$ 55.90
Compra acima de R$ 50: false'
exige '(^|[[:space:]])const([[:space:]]|\()' "a taxa de entrega e uma constante"
