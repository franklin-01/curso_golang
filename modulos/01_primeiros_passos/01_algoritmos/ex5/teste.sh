compila
exata "$(cat modelo.txt)"
verifica "o codigo tem pelo menos 2 comentarios" test "$(grep -c '^[[:space:]]*//' main.go)" -ge 2
formatado
