CORRIDA=1
compila
exata "Recebi: 1
Recebi: 2
Recebi: 3
Fim"
exige 'make\(chan int\)' "o canal continua sem buffer"
exige 'range ch' "a main recebe com range"
