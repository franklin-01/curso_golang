dependencias
f=loja.go
codigo_certo
testes_do_aluno 8
referencia $f
mutante "o pedido nao tira do estoque" $f 's/SET estoque = estoque - \?/SET estoque = estoque - 0 * ?/'
mutante "aceita pedir mais do que ha" $f 's/if disponivel < quantidade/if disponivel < 0*quantidade/'
mutante "recusa pedir tudo o que ha" $f 's/if disponivel < quantidade/if disponivel <= quantidade/'
mutante "um erro nao desfaz o pedido" $f 's/^\tif err := f\(tx\); err != nil \{/\tif err := f(tx); err != nil {\n\t\ttx.Commit()/'
mutante "o pedido usa o preco de hoje" $f 's/SELECT i\.codigo, i\.quantidade, i\.preco FROM itens i/SELECT i.codigo, i.quantidade, p.preco FROM itens i JOIN produtos p ON p.codigo = i.codigo/'
mutante "o total ignora a quantidade" $f 's/i\.Quantidade \* i\.Preco/i.Preco/'
mutante "cancelar nao devolve ao estoque" $f 's/estoque = estoque \+ i\.quantidade/estoque = estoque/'
mutante "cancela duas vezes" $f 's/ AND cancelado = 0"/ AND cancelado >= 0"/'
mutante "aceita quantidade zero" $f 's/if quantidade < 1/if quantidade < 0/'
