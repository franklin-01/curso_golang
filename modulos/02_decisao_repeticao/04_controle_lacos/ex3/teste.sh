compila
caso "ate 16" 16 "1
2
Fizz
4
Buzz
Fizz
8
Fizz
Buzz
11
Fizz
13
FizzBuzz
16"
executa 35 && verifica "multiplos de 7 nao aparecem" test "$(grep -Ec '(^| )(7|14|21|28|35)$' <<<"$SAIDA")" -eq 0
executa 105 && verifica "a quantidade de linhas esta certa" test "$(grep -Ec '(Fizz|Buzz|[0-9])$' <<<"$SAIDA")" -eq 90
exige 'continue' "usa continue"
