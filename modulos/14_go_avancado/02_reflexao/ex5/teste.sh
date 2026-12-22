f=tabela.go
codigo_certo
testes_do_aluno 8
vet
cobertura 80
referencia $f
mutante "Escrever ignora os erros de gravacao" $f 's/return c\.Error\(\)/return nil/'
mutante "um ponteiro nil vira texto" $f 's/return ""$/return "nil"/'
mutante "a ordem das colunas do arquivo e ignorada" $f 's/ordem\[i\] = \*c/_, ordem[i] = c, cols[i]/'
mutante "coluna repetida passa" $f 's/vistas\[nome\] \{/i < 0 {/'
mutante "coluna faltando passa" $f 's/len\(vistas\) < len\(cols\)/false/'
mutante "o erro nao diz a linha certa" $f 's/n, _ := c\.FieldPos\(i\)/n := 1/'
mutante "o - nao tira o campo" $f 's/etiqueta == "-"/false/'
