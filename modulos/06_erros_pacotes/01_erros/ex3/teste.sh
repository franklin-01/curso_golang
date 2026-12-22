compila
testa_go
caso "lista certa" $'a;1\nb;2' "Produtos: 2"
caso "erro na linha 2" $'a;1\n;2' "Erro: linha 2: nome vazio"
