CORRIDA=1
compila
testa_go
exata "500000500000"
exige '(^|[[:space:]])go func|wg\.Go' "usa goroutines"
