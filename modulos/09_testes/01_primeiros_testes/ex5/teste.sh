arquivo_contem cofrinho_test.go '^package cofrinho_test' "os testes ficam no pacote cofrinho_test"
codigo_certo
testes_do_aluno 6
f=cofrinho.go
referencia $f
mutante "guardar nao soma" $f 's/c\.total \+= valor/c.total = valor/'
mutante "aceita guardar 0" $f 's/valor < 1/valor < 0/'
mutante "recusa guardar 1" $f 's/valor < 1/valor <= 1/'
mutante "Falta fica negativo" $f 's/max\(c\.meta-c\.total, 0\)/c.meta - c.total/'
mutante "quebrar nao zera o total" $f 's/c\.total = 0/c.total += 0/'
mutante "quebrar devolve 0" $f 's/return total, nil/return 0*total, nil/'
mutante "pode ser quebrado duas vezes" $f 's/c\.quebrado = true/c.quebrado = false/'
mutante "devolve o erro errado para um valor invalido" $f 's/return ErrValor/return ErrQuebrado/'
