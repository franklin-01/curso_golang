CORRIDA=1
f=enquete.go
codigo_certo
testes_do_aluno 8
vet
verifica "os testes usam t.TempDir" grep -q 't\.TempDir()' enquete_test.go
verifica "os testes conferem o status 422" grep -Eq '422|StatusUnprocessableEntity' enquete_test.go
verifica "os testes conferem o status 303" grep -Eq '303|StatusSeeOther' enquete_test.go
cobertura 75
