compila
testa_go ./...
exata "Retangulo: 12.00
Circulo: 3.14"
verifica "ha um arquivo para cada forma" test -f geometria/retangulo.go -a -f geometria/circulo.go
