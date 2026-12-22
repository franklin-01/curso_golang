dependencias
codigo_certo
testes_do_aluno 6
f=armazem.go
referencia $f
mutante "Incluir usa o ID recebido" $f 's/l\.ID, l\.Marcadores = m\.ultimo, /l.Marcadores = /'
mutante "o ID de um apagado volta" $f 's/^\tm\.ultimo\+\+/\tm.ultimo = len(m.livros) + 1/'
mutante "os marcadores se repetem" $f 's/return slices\.Compact\(m\)/return m/'
mutante "os marcadores saem sem ordem" $f 's/^\tslices\.Sort\(m\)/\tslices.Sort(m); slices.Reverse(m)/'
mutante "Mudar esquece os marcadores" $f 's/l\.Marcadores = arrumar\(l\.Marcadores\)$/l.Marcadores = m.livros[i].Marcadores/'
mutante "Apagar um que nao existe da certo" $f '/Apagar/,/^}/s/return ErrNaoExiste/return nil/'
mutante "Buscar ignora o marcador" $f 's/if marcador == "" \|\|/if true ||/'
f=sqlite.go
referencia $f
mutante "o banco esquece os marcadores ao mudar" $f 's/^\t\treturn gravarMarcadores\(tx, l\)/\t\treturn nil/'
mutante "o banco perde os dados ao abrir" $f 's/^\treturn \&SQLite\{db: db\}, nil/\tdb.Exec("DELETE FROM livros")\n\treturn \&SQLite{db: db}, nil/'
