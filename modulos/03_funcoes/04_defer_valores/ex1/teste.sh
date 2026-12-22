compila
caso "10 anos" 10 "Bem-vindo!
So com um responsavel
Ate logo!"
caso "30 anos" 30 "Bem-vindo!
Pode entrar
Ate logo!"
caso "idade negativa" -1 "Bem-vindo!
Idade invalida
Ate logo!"
exige 'defer ' "usa defer"
verifica "o texto aparece uma vez so no codigo" test "$(codigo | grep -c 'Ate logo')" -eq 1
