dependencias
f=chaves.go
proibe 'math/rand' "nao usa math/rand"
codigo_certo
testes_do_aluno 8
vet
cobertura 75
referencia $f
mutante "a chave nunca vence" $f 's/AND vence > \?/AND ? > 0/'
mutante "ignora a permissao" $f 's/!slices\.Contains\(strings\.Fields\(permissoes\), permissao\)/false/'
mutante "ler vale para reler" $f 's/!slices\.Contains\(strings\.Fields\(permissoes\), permissao\)/!strings.Contains(permissoes, permissao)/'
mutante "revoga chaves dos outros" $f 's/WHERE id = \? AND dono = \?/WHERE id = ? AND ? <> 0/'
mutante "lista as chaves dos outros" $f 's/FROM chaves WHERE dono = \?/FROM chaves WHERE ? <> 0/'
mutante "nao anota o ultimo uso" $f 's/SET usada = \?/SET usada = 0*?/'
mutante "Exigir responde 401 quando falta permissao" $f 's/StatusForbidden/StatusUnauthorized/'
