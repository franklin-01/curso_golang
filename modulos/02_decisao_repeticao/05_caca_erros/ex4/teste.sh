arquivo_contem antes.txt '^	cada := valor / amigos' "antes.txt tem o programa original"
compila
caso "100 para 3" "100 3" "Cada um paga: 33
Falta dividir: 1
Moedas de 1: 1"
caso "0 para 4" "0 4" "Cada um paga: 0
Falta dividir: 0
Moedas de 1: 0"
caso "0 amigos" "100 0" "Numero de amigos invalido"
caso "valor negativo" "-5 2" "Valor invalido"
caso "os dois errados" "-5 -2" "Numero de amigos invalido"
