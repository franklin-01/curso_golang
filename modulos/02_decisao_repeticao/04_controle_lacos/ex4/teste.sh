compila
caso "deposito, saque e saldo" $'1\n100\n2\n500\n2\n30\n3\n0' 'Deposito feito
Saldo insuficiente
Saque feito
Saldo: R$ 70.00
Ate logo'
caso "sacar tudo" $'1\n50\n2\n50\n3\n0' 'Deposito feito
Saque feito
Saldo: R$ 0.00
Ate logo'
caso "valores e opcoes invalidos" $'1\n-5\n9\n1\n10\n2\n0\n3\n0' 'Valor invalido
Opcao invalida
Deposito feito
Valor invalido
Saldo: R$ 10.00
Ate logo'
verifica "o programa banco foi compilado" test -x banco
