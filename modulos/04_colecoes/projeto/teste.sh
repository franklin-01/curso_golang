compila
testa_go
esperado="Linhas: 4
Palavras: 21
Palavras diferentes: 15
Caracteres: 123
Palavra mais longa: escreveu
Mais frequentes:
  1. o           4  ****
  2. gopher      3  ***
  3. programa    2  **
  4. a           1  *
  5. arquivo     1  *"
caso "o arquivo texto.txt" "$(cat texto.txt)" "$esperado"
caso "acentos na palavra mais longa" $'ação casas' "Palavras: 2
Palavras diferentes: 2
Caracteres: 10
Palavra mais longa: casas"
caso "texto vazio" "..." "Texto vazio"
formatado
vet
verifica "o programa contador foi compilado" test -x contador
verifica "resultado.txt tem o resultado para texto.txt" \
    test "$(limpa 2>/dev/null <resultado.txt)" = "$esperado"
arquivo_contem leia.txt 'go build' "leia.txt explica como compilar"
arquivo_contem leia.txt '\./contador *<' "leia.txt explica como usar com <"
