compila
espera "sem opcoes, por nome" "Mossoro              RN     264577
Natal                RN     751300
Olinda               PE     349976
Recife               PE    1488920
Total: 4 cidade(s), 2854773 habitantes"
espera "um estado, por populacao" "Natal                RN     751300
Mossoro              RN     264577
Total: 2 cidade(s), 1015877 habitantes" -estado rn -ordem populacao
espera "populacao minima, em json" '[
  {
    "nome": "Recife",
    "estado": "PE",
    "populacao": 1488920
  }
]' -min 1000000 -formato json
espera "nenhum resultado, em json" "[]" -estado XX -formato json
espera "nenhum resultado, em texto" "Total: 0 cidade(s), 0 habitantes" -estado XX
espera_erro "ordem invalida" 2 '^Erro: ordem invalida: "x"$' -ordem x
espera_erro "formato invalido" 2 '^Erro: formato invalido: "xml"$' -formato xml
espera_erro "arquivo que nao existe" 1 '^Erro: open nada: ' -arquivo nada
