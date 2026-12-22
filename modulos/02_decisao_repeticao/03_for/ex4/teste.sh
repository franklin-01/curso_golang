compila
caso "100 por mes, meta de 1000" $'100\n1000' 'Meses: 10
Saldo: R$ 1046.22'
caso "meta alcancada no primeiro mes" $'500\n500' 'Meses: 1
Saldo: R$ 500.00'
caso "200 por mes, meta de 400" $'200\n400' 'Meses: 2
Saldo: R$ 402.00'
caso "deposito zero" $'0\n100' "Deposito invalido"
exige '(^|[[:space:]])const([[:space:]]|\()' "o rendimento e uma constante"
