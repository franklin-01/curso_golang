verifica "o arquivo onde.txt existe" test -f onde.txt
verifica "onde.txt tem o caminho desta pasta" test "$(cat onde.txt 2>/dev/null)" -ef .
