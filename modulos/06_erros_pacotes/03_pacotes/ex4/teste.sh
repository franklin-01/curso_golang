compila
testa_go ./...
caso "varios alunos" $'Ana: 8 9\nRui: 5\nBia\nLeo: x\nEva:' 'Ana         8.50  aprovado
Rui         5.00  reprovado
Erro: formato invalido
Erro: nota invalida: "x"
Erro: sem notas'
verifica "a main.go tem no maximo 30 linhas" test "$(wc -l <main.go)" -le 30
verifica "os pacotes nao mostram nada na tela" bash -c '! grep -rqE "fmt\.Print" aluno relatorio'
verifica "o codigo esta formatado" test -z "$(gofmt -l .)"
