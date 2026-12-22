compila
caso "pedra x tesoura" $'Ana\npedra\nRui\ntesoura' "pedra quebra tesoura
Vencedor: Ana"
caso "tesoura x pedra" $'Ana\ntesoura\nRui\npedra' "pedra quebra tesoura
Vencedor: Rui"
caso "papel x pedra" $'Bia\npapel\nLeo\npedra' "papel embrulha pedra
Vencedor: Bia"
caso "papel x tesoura" $'Bia\npapel\nLeo\ntesoura' "tesoura corta papel
Vencedor: Leo"
caso "tesoura x papel" $'Bia\ntesoura\nLeo\npapel' "tesoura corta papel
Vencedor: Bia"
caso "empate" $'Bia\npapel\nLeo\npapel' "Empate"
caso "jogada que nao existe" $'Bia\nfogo\nLeo\npapel' "Jogada invalida"
caso "duas jogadas iguais que nao existem" $'Bia\nfogo\nLeo\nfogo' "Jogada invalida"
