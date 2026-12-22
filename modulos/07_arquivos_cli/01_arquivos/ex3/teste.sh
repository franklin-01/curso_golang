compila
testa_go
entrada=$(cat entrada.txt)
pasta_limpa
caso "sem o arquivo de entrada" "" "Erro: numerar: open entrada.txt: no such file or directory"
echo "$entrada" >entrada.txt
exata "Linhas: 4"
verifica "numerado.txt esta certo" test "$(sed 's/ *$//' numerado.txt)" = $'  1  primeira\n  2  segunda\n  3\n  4  quarta'
