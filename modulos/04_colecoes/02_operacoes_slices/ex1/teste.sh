compila
exata "Dias uteis: [seg ter qua qui sex]
Inicio: [dom seg]
Fim: [sex sab]"
verifica "usa tres fatias" test "$(codigo | grep -Eo 'dias\[[^]]*:[^]]*\]' | wc -l)" -eq 3
