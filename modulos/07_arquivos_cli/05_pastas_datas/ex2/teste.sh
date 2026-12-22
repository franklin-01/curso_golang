compila
pasta_limpa
mkdir -p p/docs p/vazia
printf '%0120d' 0 >p/main.go
printf '%035d' 0 >p/notas.txt
printf 'escondido na subpasta' >p/docs/x
espera "uma pasta" "         -  docs/
       120  main.go
        35  notas.txt
         -  vazia/
2 arquivo(s), 2 pasta(s), 155 bytes" p
espera "uma pasta vazia" "0 arquivo(s), 0 pasta(s), 0 bytes" p/vazia
espera "sem argumento, a pasta atual" "         -  p/
0 arquivo(s), 1 pasta(s), 0 bytes"
espera_erro "pasta que nao existe" 1 '^Erro: open nada: no such file' nada
