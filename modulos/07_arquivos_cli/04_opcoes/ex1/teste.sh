compila
espera "sem opcoes" "oi" oi
espera "com -n 3" "bom dia
bom dia
bom dia" -n 3 bom dia
espera "com -n 2 e -maiusculas" "BOM DIA
BOM DIA" -n 2 -maiusculas bom dia
espera_erro "valor invalido para -n" 2 'invalid value "x" for flag -n' -n x oi
