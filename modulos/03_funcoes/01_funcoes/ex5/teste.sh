compila
testa_go
caso "dois funcionarios" $'Ana\n170\n20\nRui\n100\n10\nfim' 'Ana          3500.00    350.00   3150.00
Rui          1000.00      0.00   1000.00
Total: R$ 4150.00'
caso "nenhum funcionario" fim 'Total: R$ 0.00'
