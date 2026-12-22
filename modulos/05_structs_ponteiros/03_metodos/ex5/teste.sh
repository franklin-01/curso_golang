compila
caso "exemplo do enunciado" $'2\nentrar ABC 8\nentrar DEF 9\nentrar GHI 9\nsair ABC 11\nmapa\nentrar DEF 12\nsair XYZ 12\nsair DEF 8\nmapa' "ABC na vaga 1
DEF na vaga 2
Lotado
ABC pagou 18
1: livre
2: DEF
DEF ja esta estacionado
XYZ nao encontrado
Hora invalida
1: livre
2: DEF
Recebido: 18"
caso "vaga reaproveitada e primeira hora" $'3\nentrar A 1\nentrar B 1\nsair A 1\nentrar C 2\nsair C 3\nmapa' "A na vaga 1
B na vaga 2
A pagou 10
C na vaga 1
C pagou 10
1: livre
2: B
3: livre
Recebido: 20"
exige '^type Estacionamento struct' "ha uma struct Estacionamento"
verifica "o Estacionamento tem pelo menos 3 metodos" \
    test "$(codigo | grep -Ec '^func \([a-z]+ \*?Estacionamento\)')" -ge 3
