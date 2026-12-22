testes_do_aluno 9
mutante "abre as 10h" loja.go 's/>= 9/>= 10/'
mutante "abre as 8h" loja.go 's/>= 9/>= 8/'
mutante "fecha as 17h nos dias uteis" loja.go 's/fecha := 18/fecha := 17/'
mutante "fecha as 19h nos dias uteis" loja.go 's/fecha := 18/fecha := 19/'
mutante "abre no domingo" loja.go 's/return false/fecha = 13/'
mutante "fecha as 12h no sabado" loja.go 's/fecha = 13/fecha = 12/'
mutante "sabado e igual aos dias uteis" loja.go 's/fecha = 13/fecha = 18/'
