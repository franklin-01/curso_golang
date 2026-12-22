compila
testa_go
caso "reiniciar mantem o recorde" $'1\n30\n2\n1\n10\n1\n25\n0' "Pontos: 30 Recorde: 30
Pontos: 0 Recorde: 30
Pontos: 10 Recorde: 30
Pontos: 35 Recorde: 35"
proibe '^var ' "nao ha variaveis de pacote"
