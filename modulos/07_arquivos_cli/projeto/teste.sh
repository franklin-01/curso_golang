arquivo_contem go.mod '^module exemplo\.com/tarefas$' "o modulo se chama exemplo.com/tarefas"
compila
verifica "ha lista/lista.go e lista/arquivo.go" test -f lista/lista.go -a -f lista/arquivo.go
verifica "o pacote lista nao mostra nada na tela" bash -c '! grep -rqE "fmt\.Print|os\.Std" lista'
arquivo_contem lista/lista.go 'ErrNaoEncontrada' "existe a sentinela ErrNaoEncontrada"
arquivo_contem lista/arquivo.go 'os\.Rename' "a gravacao usa os.Rename"
verifica "o codigo esta formatado" test -z "$(gofmt -l .)"
vet
arquivo_contem leia.txt 'go install' "leia.txt explica como instalar"
pasta_limpa
export TAREFAS_ARQUIVO=$PWD/dados.json
espera "lista vazia" "0 pendente(s)" listar
espera "lista vazia em json" "[]" listar -json
espera "adiciona a primeira" "Tarefa 1 adicionada" adicionar Comprar cafe
espera "adiciona com opcoes" "Tarefa 2 adicionada" adicionar -prioridade alta -vence 2026-03-12 Pagar a luz
espera "lista com tarefa atrasada" "  2  [ ]  alta   Pagar a luz (atrasada: 2026-03-12)
  1  [ ]  media  Comprar cafe
2 pendente(s)" listar -hoje 2026-03-13
espera "no dia do vencimento, nao esta atrasada" "  2  [ ]  alta   Pagar a luz (vence: 2026-03-12)
  1  [ ]  media  Comprar cafe
2 pendente(s)" listar -hoje 2026-03-12
espera "conclui" "Tarefa 1 concluida" feito 1
espera "adiciona a terceira" "Tarefa 3 adicionada" adicionar -prioridade baixa Ler
espera "so as pendentes" "  2  [ ]  alta   Pagar a luz (vence: 2026-03-12)
  3  [ ]  baixa  Ler
2 pendente(s)" listar -hoje 2026-03-10
espera "todas, com as concluidas no fim" "  2  [ ]  alta   Pagar a luz (vence: 2026-03-12)
  3  [ ]  baixa  Ler
  1  [x]  media  Comprar cafe
2 pendente(s)" listar -todas -hoje 2026-03-10
espera "remove" "Tarefa 3 removida" remover 3
espera "o ID nao e reaproveitado" "Tarefa 4 adicionada" adicionar Dormir
espera "remove outra" "Tarefa 4 removida" remover 4
espera "json" '[
  {
    "id": 2,
    "texto": "Pagar a luz",
    "prioridade": "alta",
    "feita": false,
    "vence": "2026-03-12"
  }
]' listar -json
antes=$(cat dados.json)
espera_erro "tarefa que nao existe" 1 '^Erro: tarefa nao encontrada: 9$' feito 9
espera_erro "remover o que nao existe" 1 '^Erro: tarefa nao encontrada: 9$' remover 9
espera_erro "id invalido" 1 '^Erro: id invalido: "x"$' feito x
espera_erro "ja concluida" 1 '^Erro: a tarefa 1 ja esta concluida$' feito 1
espera_erro "prioridade invalida" 1 '^Erro: prioridade invalida: "urgente"$' adicionar -prioridade urgente oi
espera_erro "data invalida" 1 '^Erro: data invalida: "amanha"$' adicionar -vence amanha oi
espera_erro "data invalida em listar" 1 '^Erro: data invalida: "ontem"$' listar -hoje ontem
espera_erro "sem comando" 2 '^Uso: tarefas COMANDO \[opcoes\]$'
espera_erro "adicionar sem texto" 2 '^Uso: tarefas' adicionar
espera_erro "comando desconhecido" 2 '^Uso: tarefas' voar
verifica "os erros nao alteraram os dados" test "$(cat dados.json)" = "$antes"
verifica "nao sobram arquivos temporarios" test "$(ls -A | wc -l)" -eq 1
echo '{' >dados.json
espera_erro "arquivo corrompido" 1 '^Erro: ' adicionar oi
verifica "nao grava por cima do arquivo corrompido" test "$(cat dados.json)" = '{'
unset TAREFAS_ARQUIVO
export HOME=$PWD/casa
mkdir -p "$HOME"
espera "sem TAREFAS_ARQUIVO, usa a pasta pessoal" "Tarefa 1 adicionada" adicionar oi
verifica "o arquivo .tarefas.json foi criado" test -s casa/.tarefas.json
