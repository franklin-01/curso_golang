compila
caso "exemplo do enunciado" $'passar leite 2\npassar arroz 1\npassar leite 1\npassar bolo 1\ntirar cafe\nfechar' 'Produto desconhecido
Nao esta no carrinho
arroz       1   25.00
leite       3   18.00
Total: R$ 43.00'
caso "tirar do carrinho" $'passar cafe 2\npassar feijao 2\ntirar cafe\nfechar' 'feijao      2   19.00
Total: R$ 19.00'
caso "carrinho vazio" $'passar cafe 0\npular\npassar cafe 1\ntirar cafe\nfechar' 'Quantidade invalida
Comando invalido
Carrinho vazio'
verifica "ha pelo menos 3 funcoes alem da main" test "$(codigo | grep -c '^func ')" -ge 4
proibe '^var ' "nao ha variaveis de pacote"
