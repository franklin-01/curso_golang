compila
espera "todas as contas" "2026-03-05  agua           85.50  vencida ha 5 dia(s)
2026-03-10  luz           142.30  vence hoje
2026-03-15  internet       99.90  vence em 5 dia(s)
A pagar: 327.70" -hoje 2026-03-10
espera "ate 4 dias" "2026-03-05  agua           85.50  vencida ha 5 dia(s)
2026-03-10  luz           142.30  vence hoje
A pagar: 227.80" -hoje 2026-03-10 -dias 4
espera "ate 5 dias inclui o quinto" "2026-03-05  agua           85.50  vence em 5 dia(s)
A pagar: 85.50" -hoje 2026-02-28 -dias 5
espera_erro "data invalida em -hoje" 2 '^Erro: parsing time "ontem"' -hoje ontem
pasta_limpa
echo "[{\"nome\":\"x\",\"valor\":1,\"vencimento\":\"$(date +%F)\"}]" >contas.json
espera "sem -hoje, usa o dia atual" "$(date +%F)  x               1.00  vence hoje
A pagar: 1.00"
echo '[{"nome":"luz","valor":1,"vencimento":"2026-13-01"}]' >contas.json
espera_erro "data invalida no arquivo" 1 '^Erro: conta luz: parsing time "2026-13-01"'
