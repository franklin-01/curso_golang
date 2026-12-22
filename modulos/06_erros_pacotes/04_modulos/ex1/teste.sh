arquivo_contem go.mod '^module exemplo\.com/ola$' "o modulo se chama exemplo.com/ola"
compila
exata "Ola, modulo!"
verifica "o programa ola foi compilado" test -x ola
