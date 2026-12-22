compila
pasta_limpa
caso "grava dois recados" $'comprar pao\n\nligar para Ana' "Recados gravados: 2"
verifica "recados.txt tem os dois recados" test "$(cat recados.txt)" = $'comprar pao\nligar para Ana'
caso "grava mais um" "pagar a luz" "Recados gravados: 1"
verifica "os recados antigos continuam la" test "$(cat recados.txt)" = $'comprar pao\nligar para Ana\npagar a luz'
