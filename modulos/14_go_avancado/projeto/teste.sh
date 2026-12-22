compila ./original
mv "$TMP/programa" "$TMP/original"
compila ./gerar
mv "$TMP/programa" "$TMP/gerar"
compila
testes_do_aluno 8
verifica "ha um benchmark" grep -qs 'func Benchmark' *_test.go
vet
verifica "o codigo esta formatado" test -z "$(gofmt -l .)"
arquivo_contem medidas.txt '[0-9] ?m?s' "medidas.txt tem os tempos"
verifica "original/main.go nao foi alterado" cmp -s original/main.go .referencia/original.txt
igual() { cmp -s <("$TMP/original" <"$2") <("$TMP/programa" <"$2" 2>&1); }
"$TMP/gerar" -n 20000 -erros 5 >"$TMP/v.csv"
"$TMP/gerar" -n 300 -erros 700 >"$TMP/e.csv"
printf '' >"$TMP/vazio.csv"
printf '\n' >"$TMP/quebra.csv"
printf '2026-03-10;b;x;1;5\n2026-03-11;a;y;1;5\n2026-03-11;c;z;01;0' >"$TMP/fim.csv"
printf '2026-03-10;b;x;1;5\r\n2026-03-10; b ;x y;999999999;999999999\n2026-03-10;b;x;1000000000;1\n\n\n2024-02-29;b;x;1;5\n2023-02-29;b;x;1;5\n2026-03-10;b;x;+1;5\n;b;x;1;5\n' >"$TMP/raro.csv"
{ printf 'x;'; head -c 200000 /dev/zero | tr '\0' a; printf '\n2026-03-10;'; head -c 100000 /dev/zero | tr '\0' b; printf ';x;1;5\n'; } >"$TMP/longa.csv"
verifica "a mesma saida: 20 mil linhas" igual _ "$TMP/v.csv"
verifica "a mesma saida: muitas linhas erradas" igual _ "$TMP/e.csv"
verifica "a mesma saida: arquivo vazio" igual _ "$TMP/vazio.csv"
verifica "a mesma saida: uma linha vazia" igual _ "$TMP/quebra.csv"
verifica "a mesma saida: empates, e sem quebra no fim" igual _ "$TMP/fim.csv"
verifica "a mesma saida: linhas estranhas" igual _ "$TMP/raro.csv"
verifica "a mesma saida: linhas de 200 mil bytes" igual _ "$TMP/longa.csv"
micros() { local a=${EPOCHREALTIME/[.,]/} m=999999999 t; for _ in 1 2 3; do a=${EPOCHREALTIME/[.,]/}; "$1" <"$TMP/v.csv" >/dev/null; t=$((${EPOCHREALTIME/[.,]/} - a)); ((t < m)) && m=$t; done; echo "$m"; }
antes=$(micros "$TMP/original")
agora=$(micros "$TMP/programa")
verifica "pelo menos 10 vezes mais rapido (antes $((antes / 1000)) ms, agora $((agora / 1000)) ms)" test "$antes" -ge $((agora * 10))
"$TMP/gerar" -n 1000000 >"$TMP/g.csv"
verifica "1 milhao de linhas em menos de 10 segundos" timeout 10 "$TMP/programa" <"$TMP/g.csv"
# A entrada fica aberta ate medirmos a memoria, para o programa nao sair.
mkfifo "$TMP/cano"
"$TMP/programa" <"$TMP/cano" >/dev/null 2>&1 &
pid=$!
exec 7>"$TMP/cano"
timeout 30 cat "$TMP/g.csv" >&7
sleep 0.3
mb=$(awk '/VmHWM/{print int($2 / 1024)}' "/proc/$pid/status" 2>/dev/null)
exec 7>&-
wait "$pid"
verifica "usa menos de 40 MB com 1 milhao de linhas (usou ${mb:-?} MB)" test "${mb:-999}" -lt 40
