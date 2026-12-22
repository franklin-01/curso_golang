f=fatura.go
for g in simples desconto vazia; do
    verifica "existe testdata/$g.golden" test -s testdata/$g.golden
done
testes_do_aluno 4
antes=$(cat testdata/*.golden 2>/dev/null)
area=$(mktemp -d -p "$TMP")
cp -r ./. "$area/"
for g in "$area"/testdata/*.golden; do [ -f "$g" ] && echo errado >"$g"; done
(cd "$area" && go test -count=1 -atualizar . >/dev/null 2>&1)
verifica "-atualizar grava os arquivos de novo" test -n "$antes" -a "$(cat "$area"/testdata/*.golden 2>/dev/null)" = "$antes"
mutante "os centavos perdem o zero" $f 's/%d,%02d/%d,%d/'
mutante "o subtotal ignora a quantidade" $f 's/i\.Quantidade \* i\.Preco/i.Preco/'
mutante "o desconto aparece, mas nao e aplicado" $f 's/total -= valor/total -= 0/'
mutante "falta o aviso de fatura vazia" $f 's/Nenhum item\.//'
mutante "o cliente nao aparece" $f 's/, f\.Cliente/, ""/'
mutante "as colunas desalinham" $f 's/%-15s/%s/'
