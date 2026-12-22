CORRIDA=1
v=verifica/verifica.go
arquivo_contem verifica/verifica_test.go '^package verifica_test' "os testes ficam no pacote verifica_test"
compila
codigo_certo
testes_do_aluno 6
proibe 'net/http' "o pacote verifica nao conhece a rede" $v
verifica "o codigo esta formatado" test -z "$(gofmt -l main.go verifica)"
vet
arquivo_contem leia.txt 'go test' "leia.txt explica como executar os testes"
echo "  O programa, com o servidor de testes:"
go build -o "$TMP/servidor" ./servidor
timeout 60 "$TMP/servidor" -porta 0 >"$TMP/endereco" 2>&1 &
servidor=$!
for _ in $(seq 50); do grep -q http "$TMP/endereco" && break; sleep 0.1; done
base=$(sed -n 's/^Servindo em //p' "$TMP/endereco")
espera "todos ok" "ok     200  $base/ok
ok     200  $base/ok?2
2 verificado(s): 2 ok, 0 com falha" "$base/ok" "$base/ok?2"
verifica "o codigo de saida e 0" test "$CODIGO" -eq 0
roda -prazo 300ms "$base/lento" "$base/sumiu" "$base/erro" http://localhost:1/ "$base/ok"
verifica "cada tipo de falha, na ordem" test "$SAIDA" = "falha  -    $base/lento: prazo esgotado
falha  404  $base/sumiu
falha  500  $base/erro
falha  -    http://localhost:1/: sem conexao
ok     200  $base/ok
5 verificado(s): 1 ok, 4 com falha"
verifica "o codigo de saida e 1" test "$CODIGO" -eq 1
SAIDA=$(printf '# lista\n%s\n\n%s\n' "$base/ok" "$base/ok" | timeout 5 "$TMP/programa" -n 1 | tail -n 1)
verifica "le as URLs da entrada" test "$SAIDA" = "2 verificado(s): 2 ok, 0 com falha"
roda -json "$base/ok" "$base/erro"
json=$(tr -d ' \n\r\t' <<<"$SAIDA" | sed -E 's/"ms":[0-9]+/"ms":N/g')
verifica "-json" test "$json" = "[{\"url\":\"$base/ok\",\"status\":200,\"ms\":N,\"erro\":\"\"},{\"url\":\"$base/erro\",\"status\":500,\"ms\":N,\"erro\":\"\"}]"
SAIDA=$(timeout --foreground --preserve-status -k 3 -s INT 1 "$TMP/programa" -n 1 -prazo 20s "$base/ok" "$base/lento" "$base/ok" 2>/dev/null </dev/null)
CODIGO=$?
verifica "Ctrl+C mostra o que ja foi verificado" test "$SAIDA" = "ok     200  $base/ok
falha  -    $base/lento: cancelado
falha  -    $base/ok: cancelado
3 verificado(s): 1 ok, 2 com falha"
verifica "o codigo de saida, com Ctrl+C, e 1" test "$CODIGO" -eq 1
kill "$servidor" 2>/dev/null
espera_erro "nenhuma URL" 2 '^Erro: nenhuma URL$'
espera_erro "-n invalido" 2 '^Erro: -n e -prazo devem ser maiores que zero$' -n 0 x
espera_erro "-prazo invalido" 2 '^Erro: -n e -prazo devem ser maiores que zero$' -prazo 0s x
echo "  Os seus testes, com cada defeito:"
referencia $v
mutante "um status 404 conta como ok" $v 's/r\.Status < 300/r.Status < 500/'
mutante "faz uma busca de cada vez" $v 's/for range max\(n, 1\)/for range 1/'
mutante "nao limita as buscas" $v 's/for range max\(n, 1\)/for range len(urls)/'
mutante "o prazo e ignorado" $v 's/context\.WithTimeout\(ctx, prazo\)/context.WithTimeout(ctx, 3*time.Second+0*prazo)/'
mutante "todo erro vira sem conexao" $v 's/return "(prazo esgotado|cancelado)"/return "sem conexao"/'
mutante "os resultados saem fora de ordem" $v 's/resultados\[i\] = /resultados[len(urls)-1-i] = /'
