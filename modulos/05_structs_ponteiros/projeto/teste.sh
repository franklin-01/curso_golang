compila
testa_go
caso "exemplo do enunciado" $'adicionar;Rui Dias;99999-0001;rui@exemplo.com\nadicionar;Ana Souza;99999-0002;ana@exemplo.com\nadicionar;Ana Souza;1;x@y\nadicionar;;123;a@b\ntelefone;Ana Souza;98888-7777\nbuscar;ANA\nremover;Leo\nlistar\nsair' "Contato salvo
Contato salvo
Erro: contato ja existe
Erro: nome vazio
Telefone atualizado
Ana Souza            98888-7777   ana@exemplo.com
Erro: contato nao encontrado
Ana Souza            98888-7777   ana@exemplo.com
Rui Dias             99999-0001   rui@exemplo.com
Total: 2"
caso "outros avisos" $'listar\nbuscar;x\n adicionar ; Bia ; 5 ; bia@x \nadicionar;Leo;1;semarroba\nadicionar;Leo\ndancar\ntelefone;Leo;2\nremover; Bia\nlistar\nsair' "Total: 0
Nada encontrado
Contato salvo
Erro: email invalido
Erro: comando invalido
Erro: comando invalido
Erro: contato nao encontrado
Contato removido
Total: 0"
exige '^func \([a-z]+ \*?Contato\) String\(\) string' "o Contato tem o metodo String"
verifica "os metodos da Agenda nao mostram nada" \
    bash -c '! sed -n "/^func (.*Agenda)/,/^}/p" main.go | grep -q "fmt.Print"'
formatado
vet
verifica "o programa agenda foi compilado" test -x agenda
arquivo_contem leia.txt 'adicionar;' "leia.txt mostra os comandos"
