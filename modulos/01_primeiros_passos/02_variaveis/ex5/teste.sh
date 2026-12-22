compila
exata "=== CAMPEONATO GO ===

Inicio
Gatos 0 x 0 Cachorros

Primeiro tempo
Gatos 1 x 0 Cachorros

Segundo tempo
Gatos 1 x 2 Cachorros

Troca de campo!
Cachorros 2 x 1 Gatos"
exige '(^|[[:space:]])const[[:space:]]' "usa uma constante"
verifica "cada time aparece so uma vez no codigo" \
    test "$(codigo | grep -Eo 'Gatos|Cachorros' | wc -l)" -eq 2
verifica "as 4 linhas de placar usam a mesma instrucao" \
    test "$(codigo | grep -E 'Print.*"x"' | sort | uniq -c | awk '{print $1}')" = 4
verifica "o codigo tem comentarios" grep -Eq '^[[:space:]]*//' main.go
formatado
