arquivo_contem go.mod '^module exemplo\.com/agenda$' "o modulo se chama exemplo.com/agenda"
compila
testa_go ./...
caso "exemplo do projeto 05" $'adicionar;Rui Dias;99999-0001;rui@exemplo.com\nadicionar;Ana Souza;99999-0002;ana@exemplo.com\nadicionar;Ana Souza;1;x@y\nadicionar;;123;a@b\ntelefone;Ana Souza;98888-7777\nbuscar;ANA\nremover;Leo\nlistar\nsair' "Contato salvo
Contato salvo
Erro: Ana Souza: contato ja existe
Erro: nome vazio
Telefone atualizado
Ana Souza            98888-7777   ana@exemplo.com
Erro: Leo: contato nao encontrado
Ana Souza            98888-7777   ana@exemplo.com
Rui Dias             99999-0001   rui@exemplo.com
Total: 2"
caso "outros avisos" $'listar\nbuscar;x\n adicionar ; Bia ; 5 ; bia@x \nadicionar;Leo;1;semarroba\ndancar\nremover; Bia\nlistar\nsair' "Total: 0
Nada encontrado
Contato salvo
Erro: email invalido
Erro: comando invalido
Contato removido
Total: 0"
verifica "a main.go tem no maximo 35 linhas" test "$(cat main.go 2>/dev/null | wc -l)" -le 35
verifica "contatos e comandos nao mostram nada" bash -c '! grep -rqE "fmt\.Print" contatos comandos'
verifica "o codigo esta formatado" test -z "$(gofmt -l .)"
vet
verifica "o programa agenda foi compilado" test -x agenda
arquivo_contem leia.txt 'go build' "leia.txt explica como compilar"
