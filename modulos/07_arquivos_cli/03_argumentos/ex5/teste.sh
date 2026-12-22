compila
pasta_limpa
espera "adiciona a primeira nota" "Ana: 1 nota(s), media 8.50" adicionar Ana 8.5
espera "adiciona a segunda nota" "Ana: 2 nota(s), media 7.25" adicionar Ana 6
espera "adiciona outro aluno" "Rui: 1 nota(s), media 9.00" adicionar Rui 9
espera "mostra a media" "7.25" media Ana
espera "lista em ordem" "Ana          8.5 6.0  media 7.25
Rui          9.0  media 9.00" listar
antes=$(cat notas.json)
espera_erro "nota acima de 10" 1 '^Erro: nota invalida: "11"$' adicionar Ana 11
espera_erro "nota que nao e numero" 1 '^Erro: nota invalida: "x"$' adicionar Bia x
espera_erro "media de quem nao existe" 1 '^Erro: aluno nao encontrado: Leo$' media Leo
espera_erro "remover quem nao existe" 1 '^Erro: aluno nao encontrado: Leo$' remover Leo
espera_erro "sem comando" 2 'notas adicionar NOME NOTA'
espera_erro "argumentos a menos" 2 '^Uso:' adicionar Ana
espera_erro "comando desconhecido" 2 'notas remover NOME' voar
verifica "os erros nao alteraram o arquivo" test "$(cat notas.json)" = "$antes"
espera "remove sem mostrar nada" "" remover Rui
espera "Rui foi removido" "Ana          8.5 6.0  media 7.25" listar
export NOTAS_ARQUIVO=$PWD/outro.json
espera "NOTAS_ARQUIVO muda o arquivo" "Bia: 1 nota(s), media 5.00" adicionar Bia 5
verifica "outro.json foi criado" test -s outro.json
echo '{' >outro.json
espera_erro "arquivo corrompido" 1 '^Erro: ' listar
