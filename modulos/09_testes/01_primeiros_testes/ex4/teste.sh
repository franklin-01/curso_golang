arquivo_contem pagina_test.go '^package pagina_test' "os testes ficam no pacote pagina_test"
codigo_certo
testes_do_aluno 4
referencia pagina.go
mutante "some o ultimo item" pagina.go 's/len\(lista\) > 0/len(lista) >= tamanho/'
mutante "aparece uma pagina vazia no fim" pagina.go 's/return paginas/return append(paginas, lista)/'
mutante "o tamanho 0 quebra o programa" pagina.go 's/tamanho = max\(tamanho, 1\)/if tamanho < 0 { tamanho = 1 }; if tamanho == 0 { panic("travou") }/'
mutante "a lista vazia tem uma pagina" pagina.go 's/var paginas \[\]\[\]T/var paginas [][]T; if len(lista) == 0 { return [][]T{{}} }/'
