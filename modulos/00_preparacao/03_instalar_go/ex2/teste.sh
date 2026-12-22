verifica "sistema.txt tem o sistema e o processador" \
    test "$(limpa 2>/dev/null <sistema.txt)" = "$(go env GOOS GOARCH)"
