arquivo_contem go.mod '^module exemplo\.com/estatistica$' "o modulo se chama exemplo.com/estatistica"
testa_go
vet
arquivo_contem estatistica.go '^// Package estatistica ' "o pacote tem documentacao"
for nome in Media Mediana Moda; do
    verifica "$nome tem documentacao" bash -c "grep -B1 '^func $nome(' estatistica.go | grep -q '^// ' && grep -q '^// $nome ' estatistica.go"
done
verifica "doc.txt tem a documentacao atual" test -n "$(cat doc.txt 2>/dev/null)" -a "$(cat doc.txt 2>/dev/null)" = "$(go doc -all 2>/dev/null)"
