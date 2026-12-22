CORRIDA=1
exige 'sync\.Mutex' "usa um sync.Mutex"
compila
testa_go
exata "Dentro: 500
Passaram: 1500"
