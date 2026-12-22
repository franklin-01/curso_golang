compila
testa_go
caso "tres temperaturas" $'20\n-4\n30\n-999' "Media: 15.33
Acima da media: [20 30]
Negativas: [-4]"
caso "nenhuma negativa" $'10\n20\n-999' "Media: 15.00
Acima da media: [20]
Negativas: []"
caso "nenhuma temperatura" -999 "Nenhuma temperatura"
