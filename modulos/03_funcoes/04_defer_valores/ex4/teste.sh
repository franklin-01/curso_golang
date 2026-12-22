compila
testa_go
caso "multiplos de tres" $'10\ntres' "Soma: 18"
caso "pares" $'10\npar' "Soma: 30"
caso "impares" $'10\nimpar' "Soma: 25"
caso "todos" $'10\ntodos' "Soma: 55"
caso "filtro que nao existe" $'10\nxyz' "Filtro invalido"
verifica "somarSe e chamada em um lugar so" test "$(codigo | grep -v '^func' | grep -c 'somarSe(')" -eq 1
