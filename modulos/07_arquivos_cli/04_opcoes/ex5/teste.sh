compila
pasta_limpa
espera "guarda na gaveta geral" "" guardar wifi senha da visita
espera "guarda em outra gaveta" "" guardar -gaveta trabalho ramal 2041
espera "pega o texto" "senha da visita" pegar wifi
espera "pega de outra gaveta" "2041" pegar -gaveta trabalho ramal
espera "lista todas em ordem" "geral/wifi
trabalho/ramal" listar
espera "lista uma gaveta" "trabalho/ramal" listar -gaveta trabalho
espera_erro "chave repetida" 1 '^Erro: wifi ja existe em geral \(use -forcar\)$' guardar wifi outra
espera "-forcar substitui" "" guardar -forcar wifi nova
espera "o texto foi substituido" "nova" pegar wifi
espera_erro "chave que nao existe" 1 '^Erro: ramal nao existe em geral$' pegar ramal
espera_erro "apagar o que nao existe" 1 '^Erro: x nao existe em y$' apagar -gaveta y x
espera "apaga" "" apagar -gaveta trabalho ramal
espera "a gaveta vazia desapareceu" "geral/wifi" listar
verifica "a gaveta vazia saiu do arquivo" test "$(grep -c trabalho gaveta.json)" -eq 0
verifica "so voce le o arquivo (0600)" test "$(stat -c %a gaveta.json)" = 600
espera_erro "sem comando" 2 '^Uso: gaveta COMANDO \[opcoes\]$'
espera_erro "comando desconhecido" 2 '^Uso: gaveta' voar
espera_erro "sem o texto" 2 '^Uso: gaveta' guardar wifi
espera_erro "opcao desconhecida" 2 'flag provided but not defined' listar -xyz
export GAVETA_ARQUIVO=$PWD/outra.json
espera "GAVETA_ARQUIVO muda o arquivo" "" listar
