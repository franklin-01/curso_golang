compila
caso "3 x 50 (5% de desconto)" $'50\n3' 'Subtotal: R$ 150.00
Desconto: R$ 7.50
Frete: R$ 15.00
Total: R$ 157.50'
caso "2 x 100 (10%, frete gratis)" $'100\n2' 'Subtotal: R$ 200.00
Desconto: R$ 20.00
Frete: R$ 0.00
Total: R$ 180.00'
caso "1 x 30 (sem desconto)" $'30\n1' 'Subtotal: R$ 30.00
Desconto: R$ 0.00
Frete: R$ 15.00
Total: R$ 45.00'
exige '(^|[[:space:]])const([[:space:]]|\()' "o frete e uma constante"
formatado
