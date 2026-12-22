codigo_certo
testes_do_aluno 6
referencia main.go
mutante "a media nao divide" main.go 's/soma \/= float64\(n\)/soma \/= 1/'
mutante "linhas em branco contam na media" main.go 's/^\t\t\tcontinue/\t\t\tn++; continue/'
mutante "o numero da linha comeca em 0" main.go 's/linha := 1/linha := 0/'
mutante "um numero invalido e ignorado" main.go 's/^\t\t\tfmt\.Fprintf\(erros.*/\t\t\tcontinue/'
mutante "a media de nada nao e um erro" main.go 's/n == 0/n < 0/'
mutante "o erro sai com o codigo 0" main.go 's/return 1/return 0/'
mutante "o erro vai para a saida normal" main.go 's/\(erros, "Erro/(saida, "Erro/'
mutante "a opcao errada e ignorada" main.go 's/return 2/_ = err/'
