arquivo_contem quebrado.txt 'import "fmt$' "quebrado.txt tem o programa original"
compila
exata "Iniciando...
Tudo funcionando!"
verifica "o programa conserto foi compilado" test -x conserto
verifica "saida.txt tem o resultado do programa" \
    test "$(limpa 2>/dev/null <saida.txt)" = $'Iniciando...\nTudo funcionando!'
