compila
exata "=== MARATONA GO ===
Corredor:	Ana Souza
Tempo:	2 h 36 min 24 s
Minutos por km:	3.723809523809524
Quebrou o recorde: false
Terminou em menos de 3 horas: true"
exige '(^|[[:space:]])const([[:space:]]|\()' "usa constantes"
exige '9384' "o tempo total esta no programa"
exige '7235' "o recorde esta no programa"
exige '%' "usa o resto da divisao"
exige 'float64\(' "converte antes de dividir"
exige '[^:]<|[^:]>' "usa comparacoes"
verifica "o codigo tem comentarios" grep -Eq '^[[:space:]]*//' main.go
formatado
