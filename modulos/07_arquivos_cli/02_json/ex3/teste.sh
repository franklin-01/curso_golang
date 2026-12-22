compila
testa_go
pasta_limpa
caso "primeira execucao" $'correr\nler' "Metas: 2
[ ] correr
[ ] ler"
sed -i '0,/"feita": false/s//"feita": true/' metas.json
caso "segunda execucao" "dormir cedo" "Metas: 3
[x] correr
[ ] ler
[ ] dormir cedo"
