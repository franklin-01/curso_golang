dependencias
f=estoque.go
codigo_certo
testes_do_aluno 8
referencia $f
mutante "Sair nao confere o saldo" $f 's/\) >= \?`/) >= 0*?`/'
mutante "Sair aceita uma unidade a mais" $f 's/\) >= \?`/) >= ? - 1`/'
mutante "a saida soma" $f 's/codigo, -n, /codigo, n, /'
mutante "Entrar aceita 0" $f 's/if n <= 0/if n < 0/'
mutante "o historico sai do mais antigo" $f 's/ORDER BY id DESC/ORDER BY id/'
mutante "Acabando esquece quem nao tem movimento" $f 's/LEFT JOIN/JOIN/'
mutante "Acabando nao inclui o limite" $f 's/HAVING saldo <= /HAVING saldo < /'
mutante "Acabando sai fora de ordem" $f 's/ORDER BY saldo, p\.codigo/ORDER BY saldo DESC, p.codigo/'
mutante "os erros do banco nao sao traduzidos" $f 's/case codigoRepetido:/case -1:/'
mutante "a hora nao e a do relogio" $f 's/e\.agora\(\)\.UTC\(\)/e.agora().AddDate(1, 0, 0).UTC()/'
