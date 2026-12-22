exige 't\.Run\(' "usa t.Run" imc_test.go
verifica "ha uma funcao de teste so" test "$(grep -c '^func Test' imc_test.go)" -eq 1
testes_do_aluno 8
mutante "18.5 ainda e abaixo do peso" imc.go 's/imc < 18.5/imc <= 18.5/'
mutante "18.4 ja e normal" imc.go 's/imc < 18.5/imc < 18/'
mutante "25 ainda e normal" imc.go 's/imc < 25/imc <= 25/'
mutante "24.9 ja e sobrepeso" imc.go 's/imc < 25/imc < 24.5/'
mutante "30 ainda e sobrepeso" imc.go 's/imc < 30/imc <= 30/'
mutante "29.9 ja e obesidade" imc.go 's/imc < 30/imc < 29.5/'
