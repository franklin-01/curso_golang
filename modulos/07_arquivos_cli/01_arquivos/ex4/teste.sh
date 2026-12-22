compila
testa_go
pasta_limpa
caso "primeira execucao" $'mostrar cor\ndefinir cor verde\ndefinir altura 3\nmostrar cor' "cor nao definida
verde"
verifica "config.txt foi gravado em ordem" test "$(cat config.txt)" = $'altura=3\ncor=verde'
caso "segunda execucao lembra os valores" "mostrar altura" "3"
echo "errado" >config.txt
caso "arquivo com erro" "definir cor azul" "Erro: linha 1: falta o sinal ="
verifica "o arquivo com erro nao foi alterado" test "$(cat config.txt)" = "errado"
