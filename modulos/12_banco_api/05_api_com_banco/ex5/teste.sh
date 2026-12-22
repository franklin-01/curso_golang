dependencias
f=reservas.go
codigo_certo
testes_do_aluno 8
vet
cobertura 75
referencia $f
mutante "reservas que se cruzam sao aceitas" $f 's/r\.inicio < \? AND r\.fim > \?/r.inicio = ? AND r.fim = ?/'
mutante "encostar no fim da outra e proibido" $f 's/r\.inicio < \? AND r\.fim > \?/r.inicio <= ? AND r.fim >= ?/'
mutante "a outra sala tambem fica ocupada" $f 's/r\.sala_id = \? AND r\.inicio/r.sala_id >= 0*? AND r.inicio/'
mutante "aceita reservas no passado" $f 's/n\.Inicio\.Before\(a\.agora\(\)\)/false/'
mutante "aceita mais de 8 horas" $f 's/maximo = 8 \*/maximo = 800 */'
mutante "apaga uma que ja comecou" $f 's/!inicio\.After\(a\.agora\(\)\)/inicio.IsZero()/'
mutante "ignora os lugares" $f 's/s\.lugares >= \?/s.lugares >= 0*?/'
