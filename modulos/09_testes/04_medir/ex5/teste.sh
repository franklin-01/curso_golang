f=compacta.go
codigo_certo
testes_do_aluno 15
cobertura 90
todos=$(cat ./*_test.go 2>/dev/null)
for nome in ExampleCompactar FuzzIdaEVolta FuzzDescompactar; do
    verifica "existe $nome" grep -q "^func $nome(" <<<"$todos"
done
verifica "ha dois benchmarks" test "$(grep -c '^func Benchmark' <<<"$todos")" -ge 2
verifica "os benchmarks funcionam" go test -run '^$' -bench . -benchtime 5x
for alvo in FuzzIdaEVolta FuzzDescompactar; do
    verifica "$alvo procura por 3 segundos sem achar defeitos" \
        timeout 90 go test -run '^$' -fuzz "^$alvo\$" -fuzztime 3s -parallel 4
done
referencia $f
mutante "um caractere sozinho ganha o numero 1" $f 's/n > 1 \{/n > 0 {/'
mutante "esquece a ultima sequencia" $f 's/^\tescrever\(\)$/\t_ = escrever/'
mutante "aceita digitos em Compactar" $f "s/r >= '0' \&\& r <= '9' \{ \/\/ entrada/false {/"
mutante "aceita um numero no fim" $f 's/if n > 0 \{ \/\/ sobra/if false {/'
mutante "aceita a quantidade 1" $f 's/n == 1/false/'
mutante "aceita zeros no comeco" $f 's/n == 0 \&\& r == .0./false/'
mutante "recusa a quantidade maxima" $f 's/n > limite/n >= limite/'
