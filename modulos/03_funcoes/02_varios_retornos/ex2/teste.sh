compila
testa_go
caso "8 3 5" "8 3 5" "Menor: 3
Maior: 8
Maior de 1, 2 e 3: 3"
exige '_, *[a-zA-Z0-9]+ *:?= *extremos\(' "o menor e ignorado com _"
