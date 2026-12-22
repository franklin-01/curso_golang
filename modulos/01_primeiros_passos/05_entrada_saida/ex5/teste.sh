compila
caso "saque de 387" $'Ana\n1000\n387' "Cliente: Ana
Notas de 100:     3
Notas de 50:      1
Notas de 20:      1
Notas de 10:      1
Total de notas: 6
Nao entregue: 7
Saldo final: 620
Saldo abaixo de 100: false"
caso "saque de 90" $'Rui\n150\n90' "Cliente: Rui
Notas de 100:     0
Notas de 50:      1
Notas de 20:      2
Notas de 10:      0
Total de notas: 3
Nao entregue: 0
Saldo final: 60
Saldo abaixo de 100: true"
caso "saque de 1200" $'Bia\n1300\n1200' "Cliente: Bia
Notas de 100:    12
Notas de 50:      0
Notas de 20:      0
Notas de 10:      0
Total de notas: 12
Nao entregue: 0
Saldo final: 100
Saldo abaixo de 100: false"
verifica "o codigo tem comentarios" grep -Eq '^[[:space:]]*//' main.go
formatado
