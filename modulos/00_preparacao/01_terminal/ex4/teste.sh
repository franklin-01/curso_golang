if [[ -f inventario.txt ]]; then
    verifica "a primeira linha e o titulo" test "$(head -n 1 inventario.txt | limpa)" = "Inventario do armario"
    verifica "a ultima linha e o encerramento" test "$(tail -n 1 inventario.txt | limpa)" = "Fim da lista"
fi
arquivo_contem inventario.txt 'casaco\.txt' "a lista tem casaco.txt"
arquivo_contem inventario.txt 'sapato\.txt' "a lista tem sapato.txt"
arquivo_contem inventario.txt '\.cofre\.txt' "a lista tem o arquivo oculto"
