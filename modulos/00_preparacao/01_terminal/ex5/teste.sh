verifica "o arquivo frase.txt existe" test -f frase.txt
verifica "as quatro palavras estao na ordem, uma por linha" \
    test "$(limpa 2>/dev/null <frase.txt)" = $'eu\nja\nuso\nlinux'
