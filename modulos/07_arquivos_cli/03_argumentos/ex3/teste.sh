compila
pasta_limpa
printf 'ola mundo\ncafe\nbom dia\n' >a.txt
printf 'ab cdef\n' >b.txt
espera "um arquivo" "      1      2      8 b.txt" b.txt
espera "dois arquivos e o total" "      3      5     23 a.txt
      1      2      8 b.txt
      4      7     31 total" a.txt b.txt
espera_erro "um arquivo que nao existe" 1 '^Erro: open nada: no such file' nada b.txt
verifica "os outros arquivos continuam sendo contados" grep -q '2      8 b.txt$' <<<"$SAIDA"
espera_erro "sem argumentos" 2 '^Uso: contar ARQUIVO\.\.\.$'
