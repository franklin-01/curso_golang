f=multa.go
arquivo_contem antes.txt 'Calcular[[:space:]]+[0-9]' "antes.txt tem a cobertura inicial"
testes_do_aluno 5
cobertura 100
mutante "nao olha se a pessoa esta bloqueada" $f 's/if p\.Bloqueada/if false/'
mutante "o decimo dia ja custa 3" $f 's/dias > 10/dias >= 10/; s/valor \+= dias - 10/valor += dias - 9/'
mutante "os dias a mais nao custam mais" $f 's/valor \+= dias - 10/valor += 0/'
mutante "aluno paga inteiro" $f 's/valor \/= 2/valor \/= 1/'
mutante "nao ha multa maxima" $f 's/maxima = 50/maxima = 999/'
mutante "a metade do aluno vem depois do maximo" $f 's/^\tif p\.Aluno \{/\tvalor = min(valor, maxima); if p.Aluno {/'
