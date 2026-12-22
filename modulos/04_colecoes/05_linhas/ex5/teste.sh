compila
caso "o arquivo turma.txt" "$(cat turma.txt)" 'Bia Lima             9.50  aprovado
Ana Maria Souza      7.00  aprovado
Caio Reis            4.50  reprovado
Problemas:
linha 3: nota invalida "x"
linha 5: sem notas
linha 6: formato invalido
Melhor aluno: Bia Lima'
caso "empate em ordem alfabetica e linha em branco" $'Rui: 8\n\nAna: 8\nLeo: 11' 'Ana                  8.00  aprovado
Rui                  8.00  aprovado
Problemas:
linha 4: nota invalida "11"
Melhor aluno: Ana'
caso "nenhum aluno valido" "oi" "Nenhum aluno
Problemas:
linha 1: formato invalido"
executa "Ana: 8" && verifica "sem problemas, a secao nao aparece" test "$(grep -c Problemas <<<"$SAIDA")" -eq 0
