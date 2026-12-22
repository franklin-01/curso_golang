f=cambio.go
arquivo_contem cambio_test.go '^package cambio_test' "os testes ficam no pacote cambio_test"
proibe 'time\.Sleep' "nao usa time.Sleep" cambio_test.go
testes_do_aluno 5
mutante "a conta esta errada" $f 's/dolares \* c\.cotacao/dolares + c.cotacao/'
mutante "pergunta sempre a fonte" $f 's/< validade/< 0/'
mutante "nunca atualiza a cotacao" $f 's/validade = time\.Hour/validade = 999 * time.Hour/'
mutante "com 1 hora exata, ainda usa a antiga" $f 's/< validade/<= validade/'
mutante "nao usa a cotacao velha quando a fonte falha" $f 's/^\t\tif c\.cotacao > 0 \{/\t\tif false {/'
mutante "depois de uma falha, espera 1 hora para tentar" $f 's/^\t\t\treturn nil .*/c.quando = c.agora(); return nil/'
mutante "aceita uma cotacao zero" $f 's/nova <= 0/nova < 0/'
mutante "nao devolve ErrSemCotacao" $f 's/"%w: %v", ErrSemCotacao/"%v: %v", ErrSemCotacao/'
