compila
caso "exemplo do enunciado" $'chegar Ana\nchegar Rui\nurgente Bia\nver\natender\ndesistir Ana\natender\natender\nsair' "1. Bia
2. Ana
3. Rui
Atendendo Bia
Ana saiu da fila
Atendendo Rui
Fila vazia
Atendidos: [Bia Rui]"
caso "avisos" $'ver\nchegar Ana\ndesistir Leo\ndancar\nver\nsair' "Fila vazia
Leo nao esta na fila
Comando invalido
1. Ana
Atendidos: []"
caso "desistir no fim da fila" $'chegar A\nchegar B\nchegar C\ndesistir C\nver\nsair' "C saiu da fila
1. A
2. B
Atendidos: []"
verifica "ha pelo menos 3 funcoes alem da main" test "$(codigo | grep -c '^func ')" -ge 4
proibe '^var ' "nao ha variaveis de pacote"
