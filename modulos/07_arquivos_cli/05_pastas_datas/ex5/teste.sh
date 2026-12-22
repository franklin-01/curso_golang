compila
pasta_limpa
espera "sem nada escrito" "Diario vazio" listar
espera "escreve em um dia" "" escrever -data 2026-03-10 Aprendi sobre datas
espera "escreve em outro dia" "" escrever -data 2026-02-01 Comecei o modulo
espera "acrescenta ao mesmo dia" "" escrever -data 2026-03-10 "Fiz os exercicios"
verifica "o arquivo esta no lugar certo" test -f diario/2026/03/2026-03-10.txt
espera "le um dia" "Aprendi sobre datas
Fiz os exercicios" ler -data 2026-03-10
echo "aprendi isca" >diario/2026/03/rascunho.md
espera "lista em ordem" "2026-02-01  1 linha(s)
2026-03-10  2 linha(s)" listar
espera "busca em qualquer caixa" "2026-03-10: Aprendi sobre datas" buscar APRENDI
espera_erro "dia sem nada" 1 '^Erro: nada escrito em 2026-03-11$' ler -data 2026-03-11
espera_erro "data invalida" 1 '^Erro: data invalida: "x"$' escrever -data x oi
espera_erro "busca sem resultado" 1 '^Erro: nada encontrado$' buscar xyz
espera_erro "sem comando" 2 '^Uso: diario COMANDO \[opcoes\]$'
espera_erro "escrever sem texto" 2 '^Uso: diario' escrever
espera_erro "comando desconhecido" 2 '^Uso: diario' voar
export DIARIO_PASTA=$PWD/outro
espera "sem -data, usa hoje" "" escrever ola
verifica "DIARIO_PASTA muda a pasta" test -f "outro/$(date +%Y/%m/%F).txt"
espera "le o dia de hoje" "ola" ler
