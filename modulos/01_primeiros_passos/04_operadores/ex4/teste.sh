esperado="Pessoa 1 entra: true
Pessoa 2 entra: false
Pessoa 3 entra: true"
compila
exata "$esperado"
exige '&&' "usa &&"
exige '\|\|' "usa ||"
verifica "a conta e feita para as 3 pessoas" test "$(codigo | grep -c '&&')" -ge 3
verifica "ha um comentario para cada pessoa" test "$(grep -c '^[[:space:]]*//' main.go)" -ge 3
formatado
verifica "portaria.txt tem o resultado do programa" \
    test "$(limpa 2>/dev/null <portaria.txt)" = "$esperado"
