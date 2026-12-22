compila
pasta_limpa
mkdir -p d/antiga
echo 1 >d/foto.JPG
echo 2 >d/leiame
echo 3 >d/notas.txt
echo 4 >d/.oculto
linhas="foto.JPG -> jpg/foto.JPG
leiame -> outros/leiame
notas.txt -> txt/notas.txt
3 arquivo(s)"
antes=$(find d | sort)
espera "simulacao" "$linhas (simulacao)" -simular d
verifica "a simulacao nao muda nada" test "$(find d | sort)" = "$antes"
espera "organiza" "$linhas" d
verifica "os arquivos foram movidos" test "$(cat d/jpg/foto.JPG d/outros/leiame d/txt/notas.txt | tr -d '\n')" = 123
verifica "pastas e ocultos ficaram no lugar" test -d d/antiga -a -f d/.oculto
echo novo >d/notas.txt
echo 5 >d/b.txt
espera_erro "destino ja existe" 1 '^Ja existe: txt/notas\.txt$' d
verifica "o arquivo existente nao foi substituido" test "$(cat d/txt/notas.txt)" = 3 -a "$(cat d/notas.txt)" = novo
verifica "os outros continuam sendo movidos" test "$SAIDA" = $'b.txt -> txt/b.txt\n1 arquivo(s)'
espera_erro "sem a pasta" 2 '^Uso: organizar \[-simular\] PASTA$'
espera_erro "pasta que nao existe" 1 '^Erro: open nada: ' nada
