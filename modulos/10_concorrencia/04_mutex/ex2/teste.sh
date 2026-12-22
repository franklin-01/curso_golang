CORRIDA=1
compila
testa_go
exata "comecou
100 5050 100"
proibe 'sync\.(RW)?Mutex' "nao usa mutex"
exige 'CompareAndSwap' "o maior usa CompareAndSwap"
