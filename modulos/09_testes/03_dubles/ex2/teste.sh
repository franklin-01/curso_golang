f=lembrete.go
arquivo_contem lembrete_test.go '^package lembrete_test' "os testes ficam no pacote lembrete_test"
testes_do_aluno 4
mutante "avisa todas as datas" $f 's/c\.Data != amanha/false/'
mutante "a mensagem nao tem a hora" $f 's/ as "\+c\.Hora/"/'
mutante "manda para o nome, e nao para o telefone" $f 's/Avisar\(c\.Telefone/Avisar(c.Paciente/'
mutante "para no primeiro erro" $f 's/^\t\t\tcontinue$/\t\t\tif c.Data == amanha { break }; continue/'
mutante "conta os avisos que falharam" $f 's/erros = append/enviados++; erros = append/'
mutante "esconde os erros" $f 's/errors\.Join\(erros\.\.\.\)/errors.Join()/'
mutante "devolve so o primeiro erro" $f 's/errors\.Join\(erros\.\.\.\)/errors.Join(erros[:min(1, len(erros))]...)/'
mutante "perde a causa do erro" $f 's/%w/%v/'
mutante "o erro nao diz o paciente" $f 's/, c\.Paciente, err/, "", err/'
