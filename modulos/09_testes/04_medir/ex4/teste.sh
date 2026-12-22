f=inverso.go
arquivo_contem fuzz_test.go 'f\.Add\(' "ha sementes com f.Add"
codigo_certo
testes_do_aluno 4
mutante "Inverter trabalha com bytes" $f 's/\[\]rune\(s\)/[]byte(s)/'
mutante "Palindromo quebra com o texto vazio" $f 's/^\tn := normalizar\(s\)/\tn := normalizar(s); _ = n[0]/'
for alvo in FuzzInverter FuzzPalindromo; do
    verifica "$alvo procura por 3 segundos sem achar defeitos" \
        timeout 90 go test -run '^$' -fuzz "^$alvo\$" -fuzztime 3s -parallel 4
done
verifica "ha entradas gravadas em testdata/fuzz" test -n "$(find testdata/fuzz -type f 2>/dev/null)"
