arquivo_contem go.mod '^module exemplo\.com/conversor$' "o modulo se chama exemplo.com/conversor"
testa_go ./...
compila ./cmd/c2f
caso "25 graus Celsius" 25 "77.0 F"
compila ./cmd/f2c
caso "77 graus Fahrenheit" 77 "25.0 C"
exige 'exemplo\.com/conversor/temperatura' "c2f usa o pacote temperatura" cmd/c2f/main.go
exige 'exemplo\.com/conversor/temperatura' "f2c usa o pacote temperatura" cmd/f2c/main.go
