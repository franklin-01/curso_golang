compila
testa_go
caso "4 9 2" "4 9 2" "Maior: 9"
verifica "maiorDeTres usa a funcao maior" test "$(codigo | grep -Eo 'maior\(' | wc -l)" -ge 2
proibe '(^|[^a-zA-Z])max\(' "nao usa a funcao max"
