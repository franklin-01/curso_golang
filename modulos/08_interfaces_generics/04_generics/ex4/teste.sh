compila
testa_go
espera "por vendedor, que e o padrao" "Ana: 2 venda(s), 350.50
Rui: 1 venda(s), 80.00"
espera "por mes" "1: 1 venda(s), 50.50
2: 2 venda(s), 380.00" -por mes
espera_erro "campo invalido" 2 '^Erro: campo invalido: "x"$' -por x
exige 'io\.Writer' "o resumo e escrito em um io.Writer"
