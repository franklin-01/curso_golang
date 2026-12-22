compila
testa_go
verifica "o rodape esta so no layout" test "$(grep -l '<footer' paginas/*.html | wc -l)" -eq 1
