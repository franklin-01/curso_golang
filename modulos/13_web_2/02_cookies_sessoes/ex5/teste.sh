dependencias
f=sessoes.go
proibe 'math/rand' "nao usa math/rand"
codigo_certo
testes_do_aluno 8
vet
cobertura 75
referencia $f
mutante "a sessao nao vence sem uso" $f 's/semUso +=.*/semUso = 9000 * time.Hour/'
mutante "a sessao nao vence em 24 horas" $f 's/total +=.*/total = 9000 * time.Hour/'
mutante "Usuario nao renova" $f 's/>= intervalo/>= 9000*time.Hour/'
mutante "EncerrarOutras encerra todas" $f 's/hash <> \?/? <> 0/'
mutante "EncerrarOutras atinge outros usuarios" $f 's/usuario = \? AND/? <> 0 AND/'
mutante "Limpar apaga tambem as que valem" $f 's/WHERE NOT \("\+vale\+"\)/WHERE 1 OR ("+vale+")/'
mutante "Encerrar nao faz nada" $f 's/DELETE FROM sessoes WHERE hash = \?"/DELETE FROM sessoes WHERE hash = ? AND 0"/'
