codigo_certo
testes_do_aluno 5
proibe 'strings\.Join' "nao usa strings.Join" rapido.go
arquivo_contem bench.txt 'BenchmarkJuntar.*ns/op.*allocs/op' "bench.txt tem as medidas com a memoria"
bench=$(go test -run '^$' -bench . -benchtime 20x 2>/dev/null)
for b in JuntarLento Juntar ContarLento Contar; do
    verifica "Benchmark$b funciona" grep -Eq "^Benchmark$b(-[0-9]+)?[[:space:]]" <<<"$bench"
done
mutante "Juntar poe o separador no fim" rapido.go 's/return ([a-z]+)\.String\(\)/if len(partes) > 0 { \1.WriteString(sep) }; return \1.String()/'
