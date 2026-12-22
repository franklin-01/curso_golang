testes_do_aluno 4
mutante "nenhum ano e bissexto" ano.go 's/return .*/return false/'
mutante "todo ano e bissexto" ano.go 's/return .*/return true/'
mutante "esquece a regra do 100" ano.go 's/return .*/return ano%4 == 0/'
mutante "esquece a regra do 400" ano.go 's/ \|\| ano%400 == 0//'
mutante "todo ano par e bissexto" ano.go 's/ano%4 ==/ano%2 ==/'
