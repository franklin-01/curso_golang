testes_do_aluno 3
mutante "o desconto nao e aplicado" preco.go 's/return valor - .*/return valor/'
mutante "tira 1 a mais" preco.go 's/percentual\/100/percentual\/100 - 1/'
mutante "nao ha desconto maximo" preco.go 's/maximo = 50/maximo = 100/'
mutante "com 0%, da o desconto maximo" preco.go 's/percentual > maximo/percentual > maximo || percentual == 0/'
