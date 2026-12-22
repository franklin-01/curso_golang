arquivo_contem hora_test.go '^package hora_test' "os testes ficam no pacote hora_test"
testes_do_aluno 5
mutante "troca a hora com o minuto" hora.go 's/return int\(h\), int\(m\)/return int(m), int(h)/'
mutante "aceita a hora 24" hora.go 's/h > 23/h > 24/'
mutante "recusa a hora 23" hora.go 's/h > 23/h > 22/'
mutante "aceita o minuto 60" hora.go 's/m > 59/m > 60/'
mutante "recusa o minuto 59" hora.go 's/m > 59/m > 58/'
mutante "aceita qualquer separador" hora.go "s/ \|\| texto\[2\] != ':'//"
mutante "letras viram zero" hora.go 's/err1 != nil \|\| err2 != nil/false \&\& err1 != err2/'
mutante "devolve ErrLimite no lugar de ErrFormato" hora.go 's/0, 0, ErrFormato/0, 0, ErrLimite/'
mutante "devolve ErrFormato no lugar de ErrLimite" hora.go 's/0, 0, ErrLimite/0, 0, ErrFormato/'
