compila
testa_go
caso "varias consultas" $'cafe 2\npao 10\nbolo 1\nleite -1\nfim' 'R$ 30.00
R$ 72.00
Consulta invalida
Consulta invalida
Falhas: 2'
caso "nenhuma consulta" fim "Falhas: 0"
