f=etiqueta.go
exige 't\.Run\(' "usa t.Run" etiqueta_test.go
testes_do_aluno 8
mutante "nao tira os espacos" $f 's/strings\.TrimSpace\(e\)/e/'
mutante "nao passa para minusculas" $f 's/strings\.ToLower\(strings\.TrimSpace\(e\)\)/strings.TrimSpace(e)/'
mutante "aceita vazias" $f 's/e == "" \|\| //'
mutante "aceita repetidas" $f 's/ \|\| slices\.Contains\(resultado, e\)/ || slices.Contains(resultado, "\\x00")/'
mutante "devolve em ordem alfabetica" $f 's/return resultado/slices.Sort(resultado); return resultado/'
mutante "devolve nil quando nada sobra" $f 's/resultado := \[\]string\{\}/var resultado []string/'
mutante "muda a lista recebida" $f 's/resultado := \[\]string\{\}/resultado := lista[:0]; if lista == nil { resultado = []string{} }/'
