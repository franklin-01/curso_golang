CORRIDA=1
compila
exata "casa: 4
computador: 10
sol: 3"
exige 'sync\.WaitGroup' "usa um sync.WaitGroup"
verifica "ha um time.Sleep so, o de medir" test "$(grep -c 'time\.Sleep' main.go)" -eq 1
