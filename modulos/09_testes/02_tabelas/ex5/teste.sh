f=romano.go
arquivo_contem romano_test.go '^package romano_test' "os testes ficam no pacote romano_test"
codigo_certo
testes_do_aluno 16
referencia $f
mutante "4 vira IIII" $f 's/\{4, "IV"\}, //'
mutante "90 vira LXXXX" $f 's/\{90, "XC"\}, //'
mutante "D vale 400" $f 's/\{500, "D"\}/{400, "D"}/'
mutante "De aceita 0" $f 's/n < 1/n < 0/'
mutante "De aceita 4000" $f 's/n > 3999/n > 4000/'
mutante "De recusa 3999" $f 's/n > 3999/n > 3998/'
mutante "Para aceita numeros mal escritos" $f 's/certo != s/certo == "?"/'
mutante "Para aceita minusculas" $f 's/n, resto := 0, s$/s = strings.ToUpper(s); n, resto := 0, s/'
