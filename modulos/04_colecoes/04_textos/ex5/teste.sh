compila
testa_go
caso "fraca e forte" $'Golang\nG0lang#Curso\nsair' "Fraca:
- tem menos de 8 caracteres
- falta numero
- falta simbolo
Forte!
Avaliadas: 2
Fortes: 1"
caso "nenhuma" sair "Avaliadas: 0
Fortes: 0"
exige 'func.*func\(rune\) bool' "ha uma funcao que recebe outra funcao"
