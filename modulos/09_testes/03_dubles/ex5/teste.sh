f=viagem.go
arquivo_contem viagem_test.go '^package viagem_test' "os testes ficam no pacote viagem_test"
codigo_certo
testes_do_aluno 5
referencia $f
mutante "nao cancela o voo quando o hotel falha" $f 's/"hotel", err, voo\)/"hotel", err)/'
mutante "nao cancela o hotel quando a cobranca falha" $f 's/"cobranca", err, hotel, voo\)/"cobranca", err, voo)/'
mutante "cancela na ordem errada" $f 's/err, hotel, voo\)/err, voo, hotel)/'
mutante "cancela o voo que nao foi reservado" $f 's/"voo", err\)/"voo", err, voo)/'
mutante "para no primeiro cancelamento com erro" $f 's/erros = append\(erros, err\)/erros = append(erros, err); break/'
mutante "esconde o erro do cancelamento" $f 's/erros = append\(erros, err\)/_ = err/'
mutante "perde a causa original" $f 's/%s: %w/%s: %v/'
mutante "cobra 0" $f 's/Cobrar\(cliente, valor\)/Cobrar(cliente, 0)/'
mutante "troca os codigos da compra" $f 's/Voo: voo\.codigo, Hotel: hotel\.codigo/Voo: hotel.codigo, Hotel: voo.codigo/'
