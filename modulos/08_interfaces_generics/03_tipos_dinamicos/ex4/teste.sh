compila
espera "loja.json" 'aberta = true
dono.nome = "Ana"
dono.telefone = null
itens[0].nome = "cafe"
itens[0].preco = 15.5
itens[1] = {}
notas = []' loja.json
caso "um valor so" "5" ". = 5"
caso "listas dentro de listas" '[[1,[2]],"x"]' '[0][0] = 1
[0][1][0] = 2
[1] = "x"'
espera_erro "arquivo que nao existe" 1 '^Erro: open nada' nada
echo '{' >"$TMP/ruim"
espera_erro "JSON errado" 1 '^Erro: ' "$TMP/ruim"
