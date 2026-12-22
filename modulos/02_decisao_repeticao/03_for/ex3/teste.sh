compila
caso "ate 10" 10 "Soma dos pares: 30
Quantidade de pares: 5
Soma dos impares: 25"
caso "ate 1" 1 "Soma dos pares: 0
Quantidade de pares: 0
Soma dos impares: 1"
caso "ate 101" 101 "Soma dos pares: 2550
Quantidade de pares: 50
Soma dos impares: 2601"
verifica "usa um laco so" test "$(codigo | grep -Ec '(^|[[:space:]])for([[:space:]])')" -eq 1
