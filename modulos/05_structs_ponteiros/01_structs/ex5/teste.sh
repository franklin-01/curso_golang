compila
caso "dois jogos" $'Gatos 2 x 1 Patos\nRatos 0 x 0 Gatos' "Time       P  J  V  E  D  SG
Gatos      4  2  1  1  0   1
Ratos      1  1  0  1  0   0
Patos      0  1  0  0  1  -1
Linhas ignoradas: 0"
caso "desempates e linhas ruins" $'B 1 x 0 X\nA 1 x 0 Y\nC 3 x 0 Z\nA 1 x 0 A\nfoo\nA 1 y 0 B\nA -1 x 0 B\nA 1 x z B' "C          3  1  1  0  0   3
A          3  1  1  0  0   1
B          3  1  1  0  0   1
X          0  1  0  0  1  -1
Y          0  1  0  0  1  -1
Z          0  1  0  0  1  -3
Linhas ignoradas: 5"
exige '^type Time struct' "ha uma struct Time"
verifica "ha pelo menos 3 funcoes alem da main" test "$(codigo | grep -c '^func ')" -ge 4
