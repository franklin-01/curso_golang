CORRIDA=1
f=paralelo.go
codigo_certo
testes_do_aluno 4
referencia $f
mutante "os resultados saem na ordem inversa" $f 's/resultados\[i\] = r/resultados[len(lista)-1-i] = r/'
mutante "a posicao do erro comeca em 1" $f 's/"item %d: %w", i,/"item %d: %w", i+1,/'
mutante "perde a causa do erro" $f 's/"item %d: %w"/"item %d: %v"/'
mutante "devolve so o primeiro erro" $f 's/return resultados, errors\.Join\(erros\.\.\.\)/for _, err := range erros { if err != nil { return resultados, err } }; return resultados, errors.Join()/'
mutante "o panico derruba o programa" $f 's/:= recover\(\)/:= any(nil)/'
mutante "o panico e ignorado" $f 's/err = fmt\.Errorf\("panico: %v", p\)/err = nil/'
mutante "faz tudo em fila" $f 's/^\t\tgo func/\t\tfunc/'
