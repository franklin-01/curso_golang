f=medicoes.go
proibe 'ParseFloat' "nao usa ParseFloat" $f
codigo_certo
testes_do_aluno 8
vet
cobertura 85
referencia $f
mutante "os pedacos cortam linhas no meio" $f 's/return corte \+ int64\(i\) \+ 1, nil/return corte, nil/'
mutante "temperaturas negativas ficam positivas" $f 's/return -n, true/return n, true/'
mutante "aceita temperaturas com 3 algarismos inteiros" $f 's/len\(b\) > 4/len(b) > 5/'
mutante "a menor temperatura e perdida ao juntar" $f 's/a\.Min = min\(a\.Min, c\.Min\)/_ = a.Min/'
mutante "a quantidade e perdida ao juntar" $f 's/a\.Quantas \+= c\.Quantas/a.Quantas = c.Quantas/'
mutante "a lista sai sem ordem" $f 's/strings\.Compare\(a\.Nome, b\.Nome\)/strings.Compare(b.Nome, a.Nome)/'
mutante "um nome vazio passa" $f 's/i < 1/i < 0/'
