compila
testa_go
caso "tres alunos" $'8 7 9\n5 5 6\n1 2 3' "Ana: 8.0 aprovado
Rui: 5.3 recuperacao
Bia: 2.0 reprovado
Media da turma: 5.1"
verifica "as notas sao lidas em um lugar so" test "$(codigo | grep -c 'fmt.Scan')" -eq 1
verifica "ha pelo menos 3 funcoes alem da main" test "$(codigo | grep -c '^func ')" -ge 4
exige '^const' "ha uma constante de pacote"
proibe '^var ' "nao ha variaveis de pacote"
verifica "a main tem no maximo 15 linhas" test "$(sed -n '/^func main/,/^}/p' main.go | grep -c .)" -le 17
