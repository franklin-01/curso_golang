compila
espera "cumprimenta Ana" "Ola, Ana!" Ana
espera "cumprimenta um nome composto" "Ola, Ana Maria!" "Ana Maria"
espera_erro "sem argumentos, mostra o uso" 2 '^Uso: ola NOME$'
verifica "o uso nao sai na saida normal" test -z "$SAIDA"
espera_erro "argumentos demais" 2 '^Uso: ola NOME$' Ana Rui
