compila
caso "150 kWh, comercial" $'150\nc' "Energia     105.00
Taxa         10.50
Total       115.50"
caso "100 kWh, residencial" $'100\nr' "Energia      50.00
Taxa          0.00
Total        50.00"
caso "200 kWh, residencial" $'200\nr' "Energia     140.00
Taxa          0.00
Total       140.00"
caso "201 kWh, residencial" $'201\nr' "Energia     180.90
Taxa          0.00
Total       180.90"
caso "tipo x" $'50\nx' "Tipo invalido"
exige 'switch *\{' "usa um switch sem valor"
formatado
