compila
testa_go
exata "----------
Ola, Ana!
Area: 7.5
----------"
verifica "a main usa a funcao linha duas vezes" test "$(codigo | grep -Ec '^[[:space:]]+linha\(\)')" -eq 2
