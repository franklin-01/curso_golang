compila
espera "tres numeros" "11.5" 10 2.5 -1
espera "um numero" "30" 30
espera_erro "sem argumentos" 2 '^Uso: somar NUMERO\.\.\.$'
espera_erro "numero invalido" 1 '^Erro: numero invalido: "abc"$' 1 abc 2
verifica "com erro, nada sai na saida normal" test -z "$SAIDA"
