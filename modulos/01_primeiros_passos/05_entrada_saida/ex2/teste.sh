compila
caso "compra de 12.5, pagando 20" $'12.5\n20' 'Troco: R$ 7.50'
caso "compra de 99.9, pagando 100" $'99.9\n100' 'Troco: R$ 0.10'
caso "pagamento exato" $'35\n35' 'Troco: R$ 0.00'
exige 'Printf\(' "usa fmt.Printf"
