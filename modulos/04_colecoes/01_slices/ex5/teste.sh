compila
testa_go
caso "tres vendedores" $'Ana 55\nRui 30\nBia 82\nfim' "Ana       ***** 55
Rui       *** 30
Bia       ******** 82
Total: 167
Melhor: Bia
Abaixo da media: Ana Rui"
caso "todos iguais" $'Ana 20\nRui 20\nfim' "Ana       ** 20
Rui       ** 20
Total: 40
Melhor: Ana
Abaixo da media: ninguem"
caso "nenhuma venda" fim "Nenhuma venda"
