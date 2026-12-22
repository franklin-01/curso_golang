testes_do_aluno 2
arquivo_contem exemplo_test.go '^func ExampleTexto\(' "ha o exemplo de Texto"
arquivo_contem exemplo_test.go '^func ExampleDuracao_Somar\(' "ha o exemplo do metodo Somar"
mutante "a hora perde os minutos" medida.go 's/%dh%02d", minutos\/60, minutos%60/%dh", minutos\/60/'
mutante "45 minutos viram 0h45" medida.go 's/minutos < 60/minutos < 0/'
mutante "Somar subtrai" medida.go 's/d \+ outra/d - outra/'
